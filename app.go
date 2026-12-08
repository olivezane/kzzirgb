package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"kzzirgb/internal/audio"
	"kzzirgb/internal/device"
	"kzzirgb/internal/fx"
	"kzzirgb/internal/kb"
	"kzzirgb/internal/store"
)

// What a change of the profile has to write to the keyboard.
const (
	wSettings = 1 << iota
	wLighting
	wLayer0
	wLayer1
	wLayer2
	wLayer3
	wMacros
	wURL
	wAll = 1<<iota - 1
)

// App is the app's state. Everything in it is read and changed on the main
// thread, but for what the comments say the goroutines share.
type App struct {
	data *store.Data
	win  *mygo.Window
	tray *mygo.Tray
	c    *ui.Context

	quitting bool
	strs     map[string]map[string]string

	lang  *ui.Signal[string]
	theme *ui.Signal[string]
	page  *ui.Signal[string]

	// The keyboards found, the one open and its model.
	found     *ui.Signal[[]device.Found]
	kbd       *device.Keyboard
	model     *ui.Signal[*kb.Model]
	connected *ui.Signal[string] // the path of the keyboard open, "" for none
	opening   bool
	busy      *ui.Signal[int] // writes running
	lastErr   *ui.Signal[string]

	// profKey changes as another profile becomes current, or the current one
	// is replaced; edits with every change of the data.
	profKey *ui.Signal[int]
	edits   *ui.Signal[int]

	pending    int
	flushTimer func()
	saveTimer  func()
	jobs       chan func()

	// The live effects: live is what the stream goroutine draws (nil for
	// nothing), preview what it drew last.
	live      atomic.Pointer[liveConfig]
	previewMu sync.Mutex
	preview   device.Colors
	streaming *ui.Signal[bool]
	analyzer  *audio.Analyzer
	audioStop context.CancelFunc
	audioErr  *ui.Signal[string]

	pictures map[uint16]*ui.Bitmap
}

type liveConfig struct {
	kbd    *device.Keyboard
	layout *fx.Layout
	rt     *fx.Realtime
	music  *fx.Music
	gain   float64
	auto   bool
}

func newApp() *App {
	d := store.Load()
	if d.Language == "" {
		d.Language = "sc"
	}
	a := &App{
		data:      d,
		lang:      ui.NewSignal(d.Language),
		theme:     ui.NewSignal(d.Theme),
		page:      ui.NewSignal("home"),
		found:     ui.NewSignalFunc[[]device.Found](nil, sameFound),
		model:     ui.NewSignal[*kb.Model](nil),
		connected: ui.NewSignal(""),
		busy:      ui.NewSignal(0),
		lastErr:   ui.NewSignal(""),
		profKey:   ui.NewSignal(0),
		edits:     ui.NewSignal(0),
		jobs:      make(chan func(), 64),
		streaming: ui.NewSignal(false),
		analyzer:  audio.NewAnalyzer(),
		audioErr:  ui.NewSignal(""),
		pictures:  map[uint16]*ui.Bitmap{},
	}
	return a
}

func sameFound(a, b []device.Found) bool {
	return slices.EqualFunc(a, b, func(x, y device.Found) bool { return x.Info.Path == y.Info.Path })
}

// start runs the goroutines: the writer, the scanner and the stream.
func (a *App) start() {
	go func() {
		for job := range a.jobs {
			job()
		}
	}()
	go a.scan()
	go a.streamLoop()
}

// post runs fn on the main thread.
func (a *App) post(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
	}
}

// --- keyboards ---

func (a *App) scan() {
	for {
		list, err := device.Scan()
		if err != nil {
			log.Print("scan: ", err)
		}
		a.post(func() { a.setFound(list) })
		time.Sleep(2 * time.Second)
	}
}

func (a *App) setFound(list []device.Found) {
	a.found.Set(list)
	if a.kbd != nil && !slices.ContainsFunc(list, func(f device.Found) bool { return f.Info.Path == a.kbd.Info.Path }) {
		a.disconnect()
	}
	if a.kbd == nil && !a.opening && len(list) > 0 {
		pick := list[0]
		for _, f := range list {
			if f.Info.Path == a.data.LastDevice {
				pick = f
			}
		}
		a.connect(pick)
	}
}

// connect opens a keyboard, closing the one open.
func (a *App) connect(f device.Found) {
	if a.kbd != nil {
		if a.kbd.Info.Path == f.Info.Path {
			return
		}
		a.disconnect()
	}
	a.opening = true
	go func() {
		k, err := device.Open(f)
		a.post(func() {
			a.opening = false
			if err != nil {
				a.lastErr.Set(err.Error())
				return
			}
			a.kbd = k
			a.data.LastDevice = f.Info.Path
			a.useModel(k.Model)
			a.connected.Set(f.Info.Path)
			a.lastErr.Set("")
			a.updateLive()
		})
	}()
}

func (a *App) disconnect() {
	if a.kbd == nil {
		return
	}
	k := a.kbd
	a.kbd = nil
	a.connected.Set("")
	a.updateLive()
	a.jobs <- func() { k.Close() }
}

// useModel makes m the model whose profiles the pages show.
func (a *App) useModel(m *kb.Model) {
	if a.model.Peek() == m {
		return
	}
	a.data.For(m, func(i int) string { return fmt.Sprintf(a.pt("profileN"), i+1) })
	a.model.Set(m)
	a.profKey.Set(a.profKey.Peek() + 1)
	a.save()
}

// models gives the profiles of the model shown.
func (a *App) models() *store.Models {
	m := a.model.Peek()
	if m == nil {
		return nil
	}
	return a.data.For(m, func(i int) string { return fmt.Sprintf(a.pt("profileN"), i+1) })
}

// prof gives the current profile, nil without a model.
func (a *App) prof() *store.Profile {
	ms := a.models()
	if ms == nil {
		return nil
	}
	return ms.Profiles[ms.Current]
}

// --- changes ---

// changed records a change of the data: it is saved, and what flags name
// is written to the keyboard shortly.
func (a *App) changed(flags int) {
	a.edits.Set(a.edits.Peek() + 1)
	a.save()
	if flags == 0 {
		return
	}
	a.pending |= flags
	if a.flushTimer == nil {
		a.flushTimer = a.c.After(220*time.Millisecond, a.flush)
	}
}

// reloaded records that another profile is current, or the current one
// was replaced: it all goes to the keyboard.
func (a *App) reloaded() {
	a.profKey.Set(a.profKey.Peek() + 1)
	a.updateLive()
	a.changed(wAll)
}

func (a *App) save() {
	if a.saveTimer != nil {
		return
	}
	a.saveTimer = a.c.After(600*time.Millisecond, func() {
		a.saveTimer = nil
		if err := a.data.Save(); err != nil {
			a.c.Toast(fmt.Sprintf(a.pt("error"), err))
		}
	})
}

// flush writes what changed to the keyboard.
func (a *App) flush() {
	a.flushTimer = nil
	flags := a.pending
	a.pending = 0
	k, m, p := a.kbd, a.model.Peek(), a.prof()
	if k == nil || p == nil || flags == 0 {
		return
	}
	var steps []func() error
	if flags&wMacros != 0 {
		ms := store.DeviceMacros(a.data.Macros)
		steps = append(steps, func() error { return k.WriteMacros(ms) })
	}
	for layer := 0; layer < 4; layer++ {
		if flags&(wLayer0<<layer) != 0 && m.HasLayer(layer) {
			e := p.LayerEntries(m, layer)
			steps = append(steps, func() error { return k.WriteLayer(layer, e) })
		}
	}
	if flags&wURL != 0 && p.URL != "" && m.Fw != 0 {
		url := p.URL
		steps = append(steps, func() error { return k.SendURL(url) })
	}
	if flags&wSettings != 0 {
		st := p.Settings(m)
		steps = append(steps, func() error { return k.WriteSettings(st) })
	}
	if flags&wLighting != 0 && a.live.Load() == nil {
		l := p.Lighting(m)
		steps = append(steps, func() error { return k.WriteLighting(l) })
	}
	a.run(steps...)
}

// run does steps in turn on the writer goroutine.
func (a *App) run(steps ...func() error) {
	if len(steps) == 0 {
		return
	}
	a.busy.Set(a.busy.Peek() + 1)
	a.jobs <- func() {
		var err error
		for _, s := range steps {
			if err = s(); err != nil {
				break
			}
		}
		a.post(func() {
			a.busy.Set(a.busy.Peek() - 1)
			if err != nil {
				a.fail(err)
			}
		})
	}
}

func (a *App) fail(err error) {
	if errors.Is(err, device.ErrUnsupported) {
		a.c.Toast(a.pt("notSupported"))
		return
	}
	log.Print(err)
	a.lastErr.Set(err.Error())
	a.c.Toast(a.pt("deviceBusy"))
}

// writeAll writes the whole profile to the keyboard now.
func (a *App) writeAll() {
	a.pending |= wAll
	if a.flushTimer != nil {
		a.flushTimer()
	}
	a.flush()
}

// --- live effects ---

// updateLive tells the stream goroutine what to draw, from the profile.
func (a *App) updateLive() {
	p, m := a.prof(), a.model.Peek()
	var cfg *liveConfig
	if p != nil && m != nil {
		switch {
		case p.Music:
			cfg = &liveConfig{music: &fx.Music{Mode: p.MusicMode, Mix: p.MusicMix, Color: p.MusicColor.RGBA()}, gain: p.MusicGain, auto: p.MusicAutoGain}
		case p.RealtimeActive >= 0 && p.RealtimeActive < len(p.Realtime):
			cfg = &liveConfig{rt: &fx.Realtime{Layers: p.Realtime[p.RealtimeActive].FxLayers()}}
		}
		if cfg != nil {
			cfg.kbd = a.kbd
			cfg.layout = fx.NewLayout(m)
		}
	}
	was := a.live.Swap(cfg) != nil
	a.streaming.Set(cfg != nil)
	if cfg != nil && cfg.music != nil {
		a.startAudio()
	} else {
		a.stopAudio()
	}
	// The keyboard shows its own effect again.
	if was && cfg == nil && a.kbd != nil {
		a.pending |= wLighting
		if a.flushTimer == nil {
			a.flushTimer = a.c.After(300*time.Millisecond, a.flush)
		}
	}
}

func (a *App) streamLoop() {
	var colors device.Colors
	start := time.Now()
	last := start
	fails := 0
	for {
		time.Sleep(33 * time.Millisecond)
		cfg := a.live.Load()
		if cfg == nil {
			continue
		}
		now := time.Now()
		t, dt := now.Sub(start).Seconds(), now.Sub(last).Seconds()
		last = now
		switch {
		case cfg.music != nil:
			bands := a.analyzer.Bands(24, cfg.gain, cfg.auto)
			cfg.music.Render(cfg.layout, bands, t, dt, &colors)
		case cfg.rt != nil:
			cfg.rt.Render(cfg.layout, t, dt, &colors)
		}
		a.previewMu.Lock()
		a.preview = colors
		a.previewMu.Unlock()
		if cfg.kbd != nil {
			if err := cfg.kbd.Stream(&colors); err != nil {
				fails++
				if fails == 30 {
					log.Print("stream: ", err)
				}
			} else {
				fails = 0
			}
		}
	}
}

// previewColors gives what the stream drew last.
func (a *App) previewColors() *device.Colors {
	a.previewMu.Lock()
	defer a.previewMu.Unlock()
	c := a.preview
	return &c
}

func (a *App) startAudio() {
	if a.audioStop != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.audioStop = cancel
	a.audioErr.Set("")
	go func() {
		err := audio.Capture(ctx, a.analyzer.Push)
		if err != nil && ctx.Err() == nil {
			a.post(func() {
				a.audioErr.Set(err.Error())
				a.audioStop = nil
			})
		}
	}()
}

func (a *App) stopAudio() {
	if a.audioStop != nil {
		a.audioStop()
		a.audioStop = nil
	}
}

// --- helpers ---

// picture gives the keyboard picture of a model.
func (a *App) picture(m *kb.Model) *ui.Bitmap {
	if b, ok := a.pictures[m.PID]; ok {
		return b
	}
	var b *ui.Bitmap
	if data := m.Picture("keyimg.png"); data != nil {
		b, _ = ui.DecodeBitmap(data)
	}
	a.pictures[m.PID] = b
	return b
}

// effectName names effect i of model m.
func (a *App) effectName(m *kb.Model, i int) string {
	if m.Fw != 0 {
		return strings.TrimSpace(a.t(fmt.Sprintf("tc_eft%d", i+1)))
	}
	return strings.TrimSpace(a.t(fmt.Sprintf("tc_led_mode%d", i+1)))
}

// customEffect gives the index of the custom effect of m, -1 if none.
func customEffect(m *kb.Model) int {
	for i := range m.LedOpts {
		if device.IsCustomEffect(m, i) && m.LedOpts[i].Available {
			return i
		}
	}
	return -1
}
