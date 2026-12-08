package main

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"kzzirgb/internal/kb"
	"kzzirgb/internal/store"
)

var layerNames = map[int][2]string{
	0: {"默认层", "Default"}, 1: {"FN1 层", "FN1"}, 2: {"FN2 层", "FN2"}, 3: {"Tap 层", "Tap"},
}

func (a *App) layerName(l int) string {
	if a.lang.Peek() == "en" {
		return layerNames[l][1]
	}
	return layerNames[l][0]
}

// urlEntry is the entry of a key that opens the profile's address.
var urlEntry = kb.Entry{0x0B, 0, 0, 0x0A}

func (a *App) keysPage() {
	m, p := a.model.Peek(), a.prof()
	var layers []int
	for l := 0; l < 4; l++ {
		if m.HasLayer(l) {
			layers = append(layers, l)
		}
	}
	layerIdx := ui.NewSignal(0)
	sel := ui.NewSignal(-1)
	layer := func() int { return layers[layerIdx.Get()] }

	current := func() kb.Entry {
		a.edits.Get()
		if idx := sel.Get(); idx >= 0 {
			return p.Entry(m, layer(), idx)
		}
		return kb.Entry{0xFF}
	}
	assign := func(e kb.Entry) {
		idx := sel.Peek()
		if idx < 0 {
			a.c.Toast(a.pt("clickKey"))
			return
		}
		l := layers[layerIdx.Peek()]
		if e == store.DefaultEntry(m, l, idx) {
			delete(p.Layers[l], idx)
		} else {
			p.Layers[l][idx] = e.Uint32()
		}
		flags := wLayer0 << l
		switch {
		case e[0] == kb.KindMacro:
			flags |= wMacros
		case e == urlEntry:
			flags |= wURL
		}
		a.changed(flags)
	}

	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			var names []string
			for _, l := range layers {
				names = append(names, a.layerName(l))
			}
			ui.Segmented(layerIdx, names...)
			ui.Spacer()
			ui.Text(a.t("applyNow")).Style(muted)
		})
		ui.Show(func() bool { return layer() == 3 }, func() { ui.Text(a.t("layerTap")).Style(muted) })
		a.keyboard(m, kbOpts{
			Selected: func(idx int) bool { return idx == sel.Peek() },
			Marked: func(idx int) bool {
				_, ok := p.Layers[layers[layerIdx.Peek()]][idx]
				return ok
			},
			OnClick: func(idx int) { sel.Set(idx) },
			Deps:    func() { sel.Get(); layerIdx.Get(); a.edits.Get() },
		})
	})

	ui.Row().Style(card, row, s.Gap(16)).Children(func() {
		ui.Column().Style(s.Gap(4), grow).Children(func() {
			ui.Text(func() string {
				if k := m.KeyByIndex(sel.Get()); k != nil {
					return fmt.Sprintf("%s: %s", a.t("keyName"), k.Name)
				}
				return a.t("clickKey")
			}).Style(cardT)
			ui.Text(func() string {
				e := current()
				if e[0] == 0xFF {
					return ""
				}
				return a.t("current") + ": " + a.describe(e)
			}).Style(muted, s.FontSize(14))
		})
		ui.Button(a.t("disableKey")).Disabled(func() bool { return sel.Get() < 0 }).OnClick(func() { assign(kb.Entry{}) })
		ui.Button(a.t("resetKey")).Disabled(func() bool { return sel.Get() < 0 }).OnClick(func() {
			if idx := sel.Peek(); idx >= 0 {
				assign(store.DefaultEntry(m, layers[layerIdx.Peek()], idx))
			}
		})
	})

	// The functions a key can be given.
	type tabDef struct {
		name string
		body func()
	}
	chips := func(fs []kb.Func) {
		ui.Row().Style(rowWrap, s.Gap(8)).Children(func() {
			for _, f := range fs {
				ui.Box().Style(s.Dynamic(func() s.Attr {
					if current() == f.Entry {
						return chipOn
					}
					return chip
				})).OnClick(func() { assign(f.Entry) }).Children(func() { ui.Text(a.t(f.Text)) })
			}
		})
	}
	tabs := []tabDef{
		{a.t("keyFunc"), func() { a.keyPicker(assign) }},
		{a.t("tc_media"), func() { chips(kb.MediaFuncs) }},
		{a.t("tc_msfun"), func() { chips(kb.MouseFuncs) }},
		{a.t("tc_mac_def"), func() { a.macroPicker(current, assign) }},
		{a.t("tc_msg12"), func() { chips(kb.OfficeFuncs) }},
	}
	if m.Fw != 0 {
		var light, sys []kb.Func
		for _, f := range kb.LightFuncs {
			if f.Entry[0] == kb.KindLight {
				light = append(light, f)
			} else {
				sys = append(sys, f)
			}
		}
		sys = append(sys, kb.SystemFuncs...)
		sys = append(sys, kb.Func{Entry: kb.EntryOf(0x0D000000), Text: "Fn"})
		tabs = append(tabs,
			tabDef{a.t("lightFn"), func() { chips(light) }},
			tabDef{a.t("systemFn"), func() { chips(sys) }},
			tabDef{a.t("url"), func() { a.urlPicker(p, current, assign) }},
		)
	}
	tab := ui.NewSignal(0)
	var names []string
	for _, t := range tabs {
		names = append(names, t.name)
	}
	ui.Column().Style(card, s.Gap(14)).Children(func() {
		ui.Tabs(tab, names...)
		ui.DynamicOn(tab.Get, func(i int) { tabs[i].body() })
	})
}

// describe names what an entry does.
func (a *App) describe(e kb.Entry) string {
	switch {
	case e == urlEntry:
		return a.t("tc_adv_str41")
	case e[0] == kb.KindMacro:
		i := int(e[3])
		if i < len(a.data.Macros) {
			return fmt.Sprintf("%s: %s", a.t("tc_mac_def"), a.data.Macros[i].Name)
		}
	}
	return e.Describe(a.t)
}

// keyPicker gives a key a key or a combination: pressed, or picked.
func (a *App) keyPicker(assign func(kb.Entry)) {
	var held byte
	pressedKey := false
	focused := ui.NewSignal(false)
	ui.Box().Style(s.Width(s.Fill), s.Padding(18), s.Radius(10), s.BorderWidth(1.5), s.Align(s.Center),
		s.Background(s.Palette.Surface), s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			if focused.Get() {
				return s.Of(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.1)))
			}
			return s.BorderColor(s.Palette.Border)
		})).
		Focusable().FocusRing(false).
		OnFocus(func(on bool) { focused.Set(on); held = 0 }).
		OnKey(func(ev ui.KeyEvent) bool {
			u := byte(ev.Code)
			if u >= 0xE0 && u <= 0xE7 {
				if !ev.Repeat {
					held |= 1 << (u - 0xE0)
					pressedKey = false
				}
				return true
			}
			if u == 0 || ev.Repeat {
				return true
			}
			pressedKey = true
			assign(kb.KeyEntry(held, u))
			return true
		}).
		OnKeyUp(func(ev ui.KeyEvent) bool {
			u := byte(ev.Code)
			if u >= 0xE0 && u <= 0xE7 {
				if !pressedKey && held != 0 {
					assign(kb.KeyEntry(held, 0))
					pressedKey = true
				}
				held &^= 1 << (u - 0xE0)
			}
			return true
		}).
		Children(func() {
			ui.Text(a.t("pressKey")).Style(s.TextColor(s.Palette.TextMuted))
		})

	// Or modifiers and a key from lists.
	mods := make([]*ui.Signal[bool], len(kb.ModNames))
	key := ui.NewSignal("")
	var keyNames []string
	byName := map[string]byte{}
	for _, u := range kb.Usages() {
		n := kb.UsageName(u)
		if _, dup := byName[n]; !dup {
			keyNames = append(keyNames, n)
			byName[n] = u
		}
	}
	ui.Text(a.t("pickKey")).Style(muted)
	ui.Row().Style(rowWrap, s.Gap(14)).Children(func() {
		for i, mn := range kb.ModNames {
			mods[i] = ui.NewSignal(false)
			ui.Checkbox(mods[i], mn.Name)
		}
	})
	ui.Row().Style(row).Children(func() {
		ui.Select(key, keyNames).Style(s.MinWidth(180))
		ui.PrimaryButton(a.t("assign")).OnClick(func() {
			var mod byte
			for i, mn := range kb.ModNames {
				if mods[i].Peek() {
					mod |= mn.Bit
				}
			}
			u := byName[key.Peek()]
			if mod == 0 && u == 0 {
				return
			}
			assign(kb.KeyEntry(mod, u))
		})
	})
}

var macroModes = []int{kb.MacroRepeat, kb.MacroUntilKey, kb.MacroWhileHeld}

// macroPicker gives a key a macro.
func (a *App) macroPicker(current func() kb.Entry, assign func(kb.Entry)) {
	if len(a.data.Macros) == 0 {
		ui.Row().Style(row).Children(func() {
			ui.Text(a.t("noMacros")).Style(muted, grow)
			ui.Button(a.t("macros")).OnClick(func() { a.page.Set("macros") })
		})
		return
	}
	mode := ui.NewSignal(0)
	times := ui.NewSignal(1.0)
	if e := ui.Untrack(current); e[0] == kb.KindMacro {
		if i := slices.Index(macroModes, int(e[1])); i >= 0 {
			mode.Set(i)
		}
		times.Set(float64(max(e[2], 1)))
	}
	ui.Row().Style(rowWrap, s.Gap(12)).Children(func() {
		ui.Text(a.t("macroPlay")).Style(muted)
		ui.Segmented(mode, a.t("tc_macro_msg22"), a.t("tc_macro_msg24"), a.t("tc_macro_msg20"))
		ui.Show(func() bool { return mode.Get() == 0 }, func() {
			ui.Text(a.t("times")).Style(muted)
			ui.NumberInput(times, 1, 255, 1).Style(s.Width(90))
		})
	})
	ui.Row().Style(rowWrap, s.Gap(8)).Children(func() {
		for i, mc := range a.data.Macros {
			ui.Box().Style(s.Dynamic(func() s.Attr {
				if e := current(); e[0] == kb.KindMacro && int(e[3]) == i {
					return chipOn
				}
				return chip
			})).OnClick(func() {
				n := 1
				if mode.Peek() == 0 {
					n = int(times.Peek())
				}
				assign(kb.MacroEntry(i, macroModes[mode.Peek()], n))
			}).Children(func() { ui.Text(mc.Name) })
		}
	})
}

// urlPicker makes a key open an address.
func (a *App) urlPicker(p *store.Profile, current func() kb.Entry, assign func(kb.Entry)) {
	url := ui.NewSignal(p.URL)
	ui.Text(a.t("tc_adv_str42")).Style(muted)
	ui.Row().Style(row).Children(func() {
		ui.TextInput(url).Placeholder("https://").OnSubmit(func() { a.setURL(p, url.Peek(), assign) }).Style(grow)
		ui.PrimaryButton(a.t("setURL")).OnClick(func() { a.setURL(p, url.Peek(), assign) })
	})
	ui.Show(func() bool { return current() == urlEntry }, func() {
		ui.Text(func() string { return "✓ " + a.t("tc_adv_str41") }).Style(s.TextColor(s.Palette.Success))
	})
}

func (a *App) setURL(p *store.Profile, url string, assign func(kb.Entry)) {
	if len(url) == 0 || len(url) > 80 {
		a.c.Toast("The URL is incorrectly formatted or too long.")
		return
	}
	p.URL = url
	assign(urlEntry)
}
