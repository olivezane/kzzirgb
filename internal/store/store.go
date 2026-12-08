// Package store keeps the app's settings, the profiles of every keyboard
// model and the macros, as JSON in the user's configuration folder.
package store

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"kzzirgb/internal/device"
	"kzzirgb/internal/fx"
	"kzzirgb/internal/kb"
)

// Color is a colour written as #rrggbb.
type Color color.RGBA

func (c Color) MarshalText() ([]byte, error) {
	return []byte(fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)), nil
}

func (c *Color) UnmarshalText(b []byte) error {
	s := strings.TrimPrefix(string(b), "#")
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil || len(s) != 6 {
		return fmt.Errorf("bad colour %q", b)
	}
	*c = Color{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
	return nil
}

func (c Color) RGBA() color.RGBA { return color.RGBA(c) }

// Mode is the setting of a light effect.
type Mode struct {
	Brightness int   `json:"brightness"`
	Speed      int   `json:"speed"`
	Color      Color `json:"color"`
	Mix        bool  `json:"mix"`
	Direction  int   `json:"direction,omitempty"`
}

// RealtimeLayer is a software light effect on a set of keys.
type RealtimeLayer struct {
	Kind  int     `json:"kind"`
	Keys  []int   `json:"keys,omitempty"`
	Color Color   `json:"color"`
	Mix   bool    `json:"mix"`
	Speed float64 `json:"speed"`
}

// Realtime is a named real-time effect.
type Realtime struct {
	Name   string          `json:"name"`
	Layers []RealtimeLayer `json:"layers"`
}

// Profile is a configuration of one keyboard model.
type Profile struct {
	Name string `json:"name"`
	// Layers holds the keys changed from the model's defaults, by layer
	// (0 default, 1 FN1, 2 FN2, 3 Tap) and key index, as 0xAABBCCDD.
	Layers [4]map[int]uint32 `json:"layers"`
	URL    string            `json:"url,omitempty"`

	Effect int           `json:"effect"`
	Modes  []Mode        `json:"modes"`
	Custom map[int]Color `json:"custom,omitempty"`

	Debounce int  `json:"debounce"` // index in the model's DebounceUI
	Sleep    int  `json:"sleep"`    // minutes, 0 never
	TapLayer bool `json:"tapLayer"`
	TapTime  int  `json:"tapTime"`
	Knob     int  `json:"knob"`   // tc_knob1-4, for keyboards with a knob
	AutoOS   bool `json:"autoOS"` // detect the computer's system

	Realtime       []Realtime `json:"realtime,omitempty"`
	RealtimeActive int        `json:"realtimeActive"` // -1 off
	Music          bool       `json:"music"`
	MusicMode      int        `json:"musicMode"`
	MusicMix       bool       `json:"musicMix"`
	MusicColor     Color      `json:"musicColor"`
	MusicGain      float64    `json:"musicGain"`
	MusicAutoGain  bool       `json:"musicAutoGain"`
}

// NewProfile makes a profile with the model's defaults.
func NewProfile(m *kb.Model, name string) *Profile {
	p := &Profile{Name: name, Effect: max(m.DefLedIndex-1, 0), Debounce: 0, Sleep: 5, TapTime: 20,
		RealtimeActive: -1, Knob: m.KnobDef, AutoOS: true, MusicColor: Color{0, 180, 255, 255}, MusicGain: 1, MusicAutoGain: true, MusicMix: true}
	if m.DefLedIndex == 0 {
		p.Effect = 0
	}
	p.Normalize(m)
	return p
}

// Normalize fills what an older or foreign profile leaves out.
func (p *Profile) Normalize(m *kb.Model) {
	for i := range p.Layers {
		if p.Layers[i] == nil {
			p.Layers[i] = map[int]uint32{}
		}
	}
	bri := m.BrightnessSteps() - 1
	if m.DefBri >= 0 && m.DefBri <= bri {
		bri = m.DefBri
	}
	for len(p.Modes) < len(m.LedOpts) {
		p.Modes = append(p.Modes, Mode{Brightness: bri, Speed: m.SpeedSteps() / 2, Color: Color{255, 0, 0, 255}, Mix: true})
	}
	if p.Custom == nil {
		p.Custom = map[int]Color{}
	}
	if p.Effect < 0 || p.Effect >= len(m.LedOpts) {
		p.Effect = 0
	}
	if p.MusicGain <= 0 {
		p.MusicGain = 1
	}
	if p.RealtimeActive >= len(p.Realtime) {
		p.RealtimeActive = -1
	}
}

// Entry is what key idx sends in a layer.
func (p *Profile) Entry(m *kb.Model, layer, idx int) kb.Entry {
	if v, ok := p.Layers[layer][idx]; ok {
		return kb.EntryOf(v)
	}
	return DefaultEntry(m, layer, idx)
}

// DefaultEntry is what key idx sends in a layer by default.
func DefaultEntry(m *kb.Model, layer, idx int) kb.Entry {
	k := m.KeyByIndex(idx)
	if k == nil {
		return kb.Entry{}
	}
	switch layer {
	case 0:
		return k.Default
	case 1:
		return m.FN1[k.N]
	case 2:
		return m.FN2[k.N]
	}
	return kb.Entry{}
}

// LayerEntries is the whole table of a layer.
func (p *Profile) LayerEntries(m *kb.Model, layer int) (out [device.Keys]kb.Entry) {
	for _, k := range m.Keys {
		if k.Index >= 0 && k.Index < device.Keys {
			out[k.Index] = p.Entry(m, layer, k.Index)
		}
	}
	return
}

// Lighting is the profile's light setting for the keyboard.
func (p *Profile) Lighting(m *kb.Model) device.Lighting {
	l := device.Lighting{Effect: p.Effect, Sleep: p.Sleep}
	for _, md := range p.Modes {
		l.Modes = append(l.Modes, device.ModeSetting{Brightness: md.Brightness, Speed: md.Speed, Color: md.Color.RGBA(), Mix: md.Mix, Direction: md.Direction})
	}
	for i := range l.Custom {
		l.Custom[i] = color.RGBA{A: 255}
	}
	for k, c := range p.Custom {
		if k >= 0 && k < device.Keys {
			l.Custom[k] = c.RGBA()
		}
	}
	return l
}

// Settings is the profile's keyboard settings.
func (p *Profile) Settings(m *kb.Model) device.Settings {
	s := device.Settings{TapLayer: p.TapLayer, TapTime: p.TapTime, Knob: -1}
	if m.KnobIndex > 0 {
		s.Knob = p.Knob
	}
	if m.ShowAutoDetect {
		s.AutoOS = 2
		if p.AutoOS {
			s.AutoOS = 1
		}
	}
	if p.Debounce >= 0 && p.Debounce < len(m.DebounceHW) {
		s.Debounce = m.DebounceHW[p.Debounce]
	}
	if m.Fw != 0 {
		s.Sleep = p.Sleep * 2 // 30 s units
	} else {
		s.Sleep = sleepIndex(p.Sleep)
	}
	return s
}

// SleepChoices are the sleep times offered, in minutes; 0 is never.
var SleepChoices = []int{1, 3, 5, 10, 20, 30, 0}

func sleepIndex(min int) int {
	for i, v := range SleepChoices {
		if v == min {
			return i
		}
	}
	return 0
}

// RealtimeLayers turns a real-time effect into the effect engine's layers.
func (r *Realtime) FxLayers() []fx.Layer {
	var out []fx.Layer
	for _, l := range r.Layers {
		out = append(out, fx.Layer{Kind: l.Kind, Keys: l.Keys, Color: l.Color.RGBA(), Mix: l.Mix, Speed: l.Speed})
	}
	return out
}

// Macro is a recorded key sequence.
type Macro struct {
	Name   string       `json:"name"`
	Events []MacroEvent `json:"events"`
}

// MacroEvent is a key or button going down or up, then a delay.
type MacroEvent struct {
	Down  bool `json:"down"`
	Code  int  `json:"code"` // HID keyboard usage, or mouse button 1, 2, 4
	Mouse bool `json:"mouse,omitempty"`
	Delay int  `json:"delay"`
}

// Device turns macros into what the keyboard plays.
func DeviceMacros(ms []Macro) []device.Macro {
	var out []device.Macro
	for _, m := range ms {
		dm := device.Macro{Name: m.Name}
		for _, e := range m.Events {
			dm.Events = append(dm.Events, device.MacroEvent{Down: e.Down, Usage: byte(e.Code), Mouse: e.Mouse, Delay: e.Delay})
		}
		out = append(out, dm)
	}
	return out
}

// Models holds the profiles of a keyboard model.
type Models struct {
	Profiles []*Profile `json:"profiles"`
	Current  int        `json:"current"`
}

// Data is everything the app keeps.
type Data struct {
	Language   string             `json:"language"` // "sc" or "en"
	Tray       bool               `json:"tray"`     // close to the tray
	Theme      string             `json:"theme"`    // "system", "dark", "light"
	Macros     []Macro            `json:"macros"`
	Keyboards  map[string]*Models `json:"keyboards"` // by PID, "0253"
	LastDevice string             `json:"lastDevice,omitempty"`
}

// Dir is where the app keeps its files.
func Dir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "KZZIRGB")
}

func file() string { return filepath.Join(Dir(), "settings.json") }

// Load reads the app's data; a missing file gives the defaults.
func Load() *Data {
	d := &Data{Language: "sc", Tray: true, Theme: "system", Keyboards: map[string]*Models{}}
	b, err := os.ReadFile(file())
	if err == nil {
		_ = json.Unmarshal(b, d)
	}
	if d.Keyboards == nil {
		d.Keyboards = map[string]*Models{}
	}
	return d
}

// Save writes the app's data.
func (d *Data) Save() error {
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	tmp := file() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, file())
}

// For returns the profiles of a model, making three on first use.
func (d *Data) For(m *kb.Model, names func(i int) string) *Models {
	key := fmt.Sprintf("%04X", m.PID)
	ms := d.Keyboards[key]
	if ms == nil || len(ms.Profiles) == 0 {
		ms = &Models{}
		for i := 0; i < 3; i++ {
			ms.Profiles = append(ms.Profiles, NewProfile(m, names(i)))
		}
		d.Keyboards[key] = ms
	}
	for _, p := range ms.Profiles {
		p.Normalize(m)
	}
	if ms.Current < 0 || ms.Current >= len(ms.Profiles) {
		ms.Current = 0
	}
	return ms
}

// ExportProfile writes a profile to a file.
func ExportProfile(p *Profile, path string) error {
	b, err := json.MarshalIndent(struct {
		Kind    string   `json:"kind"`
		Profile *Profile `json:"profile"`
	}{"kzzirgb-profile", p}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// ImportProfile reads a profile from a file.
func ImportProfile(path string, m *kb.Model) (*Profile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var v struct {
		Profile *Profile `json:"profile"`
	}
	if err := json.Unmarshal(b, &v); err != nil || v.Profile == nil {
		return nil, fmt.Errorf("not a profile file")
	}
	v.Profile.Normalize(m)
	return v.Profile, nil
}

// ExportMacros writes macros to a file.
func ExportMacros(ms []Macro, path string) error {
	b, err := json.MarshalIndent(struct {
		Kind   string  `json:"kind"`
		Macros []Macro `json:"macros"`
	}{"kzzirgb-macros", ms}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// ImportMacros reads macros from a file.
func ImportMacros(path string) ([]Macro, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var v struct {
		Macros []Macro `json:"macros"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return v.Macros, nil
}
