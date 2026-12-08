// Package device talks to KZZI keyboards: it finds them and writes their
// settings, key layers, macros and lights in their protocols.
package device

import (
	"errors"
	"fmt"
	"image/color"
	"sync"
	"time"

	"kzzirgb/internal/hid"
	"kzzirgb/internal/kb"
)

// Keys is the size of the keyboards' key tables.
const Keys = 126

// Colors are the colours of the keys, by their index in the key tables.
type Colors [Keys]color.RGBA

// Lighting is the light effect setting of a keyboard.
type Lighting struct {
	Effect int           // index in the model's effect list, 0-based
	Modes  []ModeSetting // the setting of every effect, by index
	Custom Colors        // the colours of the custom effect
	Sleep  int           // legacy keyboards keep the sleep time with the lights
}

// ModeSetting is the setting of one light effect.
type ModeSetting struct {
	Brightness int // 0..BrightnessSteps-1
	Speed      int // 0..SpeedSteps-1
	Color      color.RGBA
	Mix        bool // rainbow colours instead of Color
	Direction  int
}

// Current is the setting of the chosen effect.
func (l *Lighting) Current() ModeSetting {
	if l.Effect >= 0 && l.Effect < len(l.Modes) {
		return l.Modes[l.Effect]
	}
	return ModeSetting{Brightness: 4, Speed: 2, Color: color.RGBA{255, 255, 255, 255}}
}

// Settings are the keyboard's own settings.
type Settings struct {
	Debounce int // hardware value
	Sleep    int // G5KB: in 30 s units, 0 never; legacy: option index
	TapLayer bool
	TapTime  int // in 10 ms units
	// Knob is what the knob does (tc_knob1-4: volume, brightness, mouse
	// wheel, arrows), -1 to leave it.
	Knob int
	// AutoOS turns the detection of the computer's system on (1) or off
	// (2); 0 leaves it.
	AutoOS int
}

// Macro is a key macro.
type Macro struct {
	Name   string
	Events []MacroEvent
}

// MacroEvent is a key or mouse button going down or up, followed by Delay.
type MacroEvent struct {
	Down  bool
	Usage byte // HID keyboard usage, or a mouse button (MouseLeft...) when Mouse
	Mouse bool
	Delay int // ms
}

// Mouse buttons of macro events.
const (
	MouseLeft   = 1
	MouseRight  = 2
	MouseMiddle = 4
)

// Keyboard is a connected keyboard.
type Keyboard struct {
	Info  hid.Info
	Model *kb.Model

	mu    sync.Mutex
	dev   hid.Device
	proto protocol
}

type protocol interface {
	readConfig(k *Keyboard) ([]byte, error)
	writeSettings(k *Keyboard, s Settings) error
	writeLighting(k *Keyboard, l Lighting) error
	writeLayer(k *Keyboard, layer int, entries [Keys]kb.Entry) error
	writeMacros(k *Keyboard, macros []Macro) error
	stream(k *Keyboard, c *Colors) error
	sendURL(k *Keyboard, url string) error
	reset(k *Keyboard) error
}

// ErrUnsupported is returned for a function the keyboard does not have.
var ErrUnsupported = errors.New("not supported by this keyboard")

// Found is a keyboard found on the system.
type Found struct {
	Info  hid.Info
	Model *kb.Model
}

// Scan lists the connected KZZI keyboards, one entry for each.
func Scan() ([]Found, error) {
	cfg := kb.LoadConfig()
	list, err := hid.Enumerate(0)
	if err != nil {
		return nil, err
	}
	var out []Found
	seen := map[string]bool{}
	for _, i := range list {
		var m *kb.Model
		if i.VID == cfg.VID && cfg.Supported(i.PID) {
			m, _ = kb.LoadModel(i.PID)
		}
		if m == nil {
			for _, p := range cfg.PIDs {
				pm, _ := kb.LoadModel(p)
				if pm != nil && pm.PIDWireless != 0 && pm.PIDWireless == i.PID && pm.VIDWireless == i.VID {
					m = pm
				}
			}
		}
		if m == nil || !suitable(m, i) {
			continue
		}
		key := fmt.Sprintf("%04X:%04X:%s", i.VID, i.PID, serialOf(i.Path))
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, Found{i, m})
	}
	return out, nil
}

// serialOf strips the collection from a Windows path, so a keyboard's
// collections count once.
func serialOf(p string) string {
	for _, sep := range []string{"&col", "&COL"} {
		if i := indexOf(p, sep); i >= 0 {
			if j := indexOf(p[i+1:], "#"); j >= 0 {
				return p[:i] + p[i+1+j:]
			}
		}
	}
	return p
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// suitable says whether a collection is the one the keyboard is configured through.
func suitable(m *kb.Model, i hid.Info) bool {
	if i.UsagePage < 0xFF00 {
		return false
	}
	if m.Fw != 0 {
		return i.FeatureLen >= 0x208
	}
	return i.FeatureLen >= 0x41 && i.FeatureLen < 0x208
}

// Open opens a found keyboard.
func Open(f Found) (*Keyboard, error) {
	d, err := hid.Open(f.Info)
	if err != nil {
		return nil, err
	}
	k := &Keyboard{Info: f.Info, Model: f.Model, dev: d}
	if f.Model.Fw != 0 {
		rid := byte(6)
		if len(f.Info.ReportIDs) > 0 {
			rid = f.Info.ReportIDs[0]
		}
		k.proto = &g5kb{rid: rid}
	} else {
		rid := byte(0x0A)
		if len(f.Info.ReportIDs) > 0 && f.Info.ReportIDs[0] != 0 {
			rid = f.Info.ReportIDs[0]
		}
		k.proto = &rkkb{rid: rid}
	}
	return k, nil
}

// Close closes the keyboard.
func (k *Keyboard) Close() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.dev == nil {
		return nil
	}
	err := k.dev.Close()
	k.dev = nil
	return err
}

func (k *Keyboard) do(f func() error) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.dev == nil {
		return errors.New("keyboard closed")
	}
	return f()
}

// ReadConfig reads the keyboard's settings block, where it has one.
func (k *Keyboard) ReadConfig() (b []byte, err error) {
	err = k.do(func() error { b, err = k.proto.readConfig(k); return err })
	return
}

// WriteSettings writes debounce, sleep and Tap layer settings.
func (k *Keyboard) WriteSettings(s Settings) error {
	return k.do(func() error { return k.proto.writeSettings(k, s) })
}

// WriteLighting writes the light effect.
func (k *Keyboard) WriteLighting(l Lighting) error {
	return k.do(func() error { return k.proto.writeLighting(k, l) })
}

// WriteLayer writes a key layer: 0 default, 1 FN1, 2 FN2, 3 Tap.
func (k *Keyboard) WriteLayer(layer int, e [Keys]kb.Entry) error {
	return k.do(func() error { return k.proto.writeLayer(k, layer, e) })
}

// WriteMacros writes the macros; keys play them by their position.
func (k *Keyboard) WriteMacros(m []Macro) error {
	return k.do(func() error { return k.proto.writeMacros(k, m) })
}

// Stream shows colours at once, for music and software effects.
func (k *Keyboard) Stream(c *Colors) error {
	return k.do(func() error { return k.proto.stream(k, c) })
}

// SendURL stores the address the web key opens.
func (k *Keyboard) SendURL(url string) error {
	return k.do(func() error { return k.proto.sendURL(k, url) })
}

// FactoryReset clears the keyboard's settings.
func (k *Keyboard) FactoryReset() error {
	return k.do(func() error { return k.proto.reset(k) })
}

func sleep(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

// planes lays out colours as the keyboards want them: three planes of Keys
// bytes, the components in the order idx gives (idx[i] is 0 for red, 1 for
// green, 2 for blue).
func planes(c *Colors, idx [3]int) []byte {
	out := make([]byte, 3*Keys)
	for k, col := range c {
		comp := [3]byte{col.R, col.G, col.B}
		for p := 0; p < 3; p++ {
			out[p*Keys+k] = comp[idx[p]%3]
		}
	}
	return out
}
