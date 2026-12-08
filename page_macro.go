package main

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"kzzirgb/internal/kb"
	"kzzirgb/internal/store"
)

// macroLimits gives how many macros, and events in each, the keyboard
// holds.
func (a *App) macroLimits() (macros, events int) {
	if m := a.model.Peek(); m != nil && m.Fw == 0 {
		return 15, 42 // 15 slots of 128 bytes, 3 bytes an event
	}
	return 32, 255
}

var mouseNames = map[int]string{1: "tc_click", 2: "tc_menu", 4: "tc_middle"}

func (a *App) eventName(e store.MacroEvent) string {
	if e.Mouse {
		return a.t(mouseNames[e.Code])
	}
	return kb.UsageName(byte(e.Code))
}

func (a *App) macrosPage() {
	cur := ui.NewSignal(0)
	rev := ui.NewSignal(0) // macros added, removed or renamed
	evRev := ui.NewSignal(0)
	recording := ui.NewSignal(false)
	delayMode := ui.NewSignal(0)
	fixed := ui.NewSignal(50.0)
	selRow := ui.NewSignal(-1)
	maxMacros, maxEvents := a.macroLimits()
	cfgDelay := max(kb.LoadConfig().MinDelay, 1)

	macro := func() *store.Macro {
		if i := cur.Peek(); i >= 0 && i < len(a.data.Macros) {
			return &a.data.Macros[i]
		}
		return nil
	}
	changed := func() {
		evRev.Set(evRev.Peek() + 1)
		a.changed(wMacros)
	}
	insert := func(evs ...store.MacroEvent) {
		mc := macro()
		if mc == nil {
			return
		}
		if len(mc.Events)+len(evs) > maxEvents {
			a.c.Toast(a.pt("tc_macro_msg18"))
			return
		}
		at := selRow.Peek() + 1
		if at <= 0 || at > len(mc.Events) {
			at = len(mc.Events)
		}
		mc.Events = append(mc.Events[:at], append(evs, mc.Events[at:]...)...)
		selRow.Set(at + len(evs) - 1)
		changed()
	}

	addDelay := func(d int) {
		mc := macro()
		if mc == nil || len(mc.Events) == 0 {
			return
		}
		i := selRow.Peek()
		if i < 0 || i >= len(mc.Events) {
			i = len(mc.Events) - 1
		}
		mc.Events[i].Delay = min(mc.Events[i].Delay+d, 65535)
		changed()
	}

	// Recording.
	var last time.Time
	record := func(e store.MacroEvent) {
		mc := macro()
		if mc == nil || !recording.Peek() {
			return
		}
		if len(mc.Events) >= maxEvents {
			recording.Set(false)
			a.c.Toast(a.pt("tc_macro_msg18"))
			return
		}
		now := time.Now()
		if n := len(mc.Events); n > 0 {
			d := cfgDelay
			switch delayMode.Peek() {
			case 0:
				d = max(int(now.Sub(last).Milliseconds()), cfgDelay)
			case 2:
				d = int(fixed.Peek())
			}
			mc.Events[n-1].Delay = d
		}
		last = now
		e.Delay = cfgDelay
		mc.Events = append(mc.Events, e)
		changed()
	}

	ui.Row().Style(s.Direction(s.Horizontal), s.Gap(16), s.Align(s.Start), s.Width(s.Fill)).Children(func() {
		// The macros.
		ui.Column().Style(card, s.Width(250), s.NoShrink(true)).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.Text(a.t("macroList")).Style(cardT, grow)
				ui.MenuButton("•••", func(mn *ui.Menu) {
					mn.Item(a.t("import")).OnClick(func() { a.importMacros(rev) })
					mn.Item(a.t("export")).Disabled(len(a.data.Macros) == 0).OnClick(a.exportMacros)
				})
			})
			ui.DynamicOn(func() [2]int { return [2]int{rev.Get(), cur.Get()} }, func(k [2]int) {
				for i, mc := range a.data.Macros {
					ui.Row().Style(row, s.Padding(8, 10), s.Radius(8), s.Cursor(s.CursorPointer),
						s.When(i == k[1], s.Background(s.Palette.Accent.Alpha(0.16))),
						s.When(i != k[1], s.Hover(s.Background(s.Palette.SurfaceHover)))).
						OnClick(func() {
							if !recording.Peek() {
								cur.Set(i)
								selRow.Set(-1)
							}
						}).Children(func() {
						ui.Text(mc.Name).Style(grow, s.SingleLine(true))
						ui.Text(fmt.Sprintf("%d", len(mc.Events))).Style(muted)
					})
				}
			})
			ui.Button("+ " + a.t("tc_macro_msg2")).Style(s.Width(s.Fill)).OnClick(func() {
				if len(a.data.Macros) >= maxMacros {
					a.c.Toast(a.pt("tc_macro_msg21"))
					return
				}
				a.data.Macros = append(a.data.Macros, store.Macro{Name: fmt.Sprintf(a.pt("macroName"), len(a.data.Macros)+1)})
				cur.Set(len(a.data.Macros) - 1)
				rev.Set(rev.Peek() + 1)
				a.changed(0)
			})
		})

		// The macro chosen.
		ui.Column().Style(card, grow, s.Width(0)).Children(func() {
			ui.DynamicOn(func() [2]int { return [2]int{rev.Get(), cur.Get()} }, func([2]int) {
				mc := macro()
				if mc == nil {
					ui.Text(a.t("emptyMacro")).Style(muted, s.Padding(30))
					return
				}
				name := ui.NewSignal(mc.Name)
				ui.Watch(name.Get, func(v, _ string) {
					if v != "" && v != mc.Name {
						mc.Name = v
						a.changed(wMacros)
					}
				})
				ui.Row().Style(row).Children(func() {
					ui.TextInput(name).Label(a.t("name")).Style(s.Width(240))
					ui.Spacer()
					ui.Button(a.t("delete")).Style(dangerBtn).Disabled(recording.Get).OnClick(func() {
						a.deleteMacro(cur.Peek())
						cur.Set(max(0, cur.Peek()-1))
						rev.Set(rev.Peek() + 1)
					})
				})
				// Recording options.
				ui.Row().Style(rowWrap, s.Gap(12)).Children(func() {
					ui.Dynamic(func() {
						if recording.Get() {
							ui.Button(a.t("stopRecord")).Style(s.TextColor(s.Palette.Danger)).OnClick(func() { recording.Set(false) })
						} else {
							ui.PrimaryButton("● " + a.t("record")).OnClick(func() {
								mc.Events = nil
								selRow.Set(-1)
								recording.Set(true)
								changed()
							})
						}
					})
					ui.Segmented(delayMode, a.t("tc_macro_auto"), a.t("tc_macro_loop2"), a.t("tc_macro_loop3")).Disabled(recording.Get)
					ui.Show(func() bool { return delayMode.Get() == 2 }, func() {
						ui.NumberInput(fixed, 1, 65535, 10).Style(s.Width(100))
						ui.Text(a.t("ms")).Style(muted)
					})
				})
				// The area that records.
				var area ui.Element
				ui.Box().Ref(&area).Style(s.Width(s.Fill), s.Padding(16), s.Radius(10), s.BorderWidth(1.5), s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						if recording.Get() {
							return s.Of(s.BorderColor(s.Palette.Danger), s.Background(s.Palette.Danger.Alpha(0.08)))
						}
						return s.Of(s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
					})).
					Focusable().FocusRing(false).
					OnKey(func(ev ui.KeyEvent) bool {
						if !recording.Peek() {
							return false
						}
						if !ev.Repeat && ev.Code != 0 {
							record(store.MacroEvent{Down: true, Code: int(ev.Code)})
						}
						return true
					}).
					OnKeyUp(func(ev ui.KeyEvent) bool {
						if !recording.Peek() {
							return false
						}
						if ev.Code != 0 {
							record(store.MacroEvent{Down: false, Code: int(ev.Code)})
						}
						return true
					}).
					OnPointer(func(ev ui.PointerEvent) {
						if !recording.Peek() || kb.LoadConfig().MacroHasMsKey == 0 {
							return
						}
						btn := map[int]int{0: 1, 1: 2, 2: 4}[ev.Button]
						switch ev.Kind {
						case ui.PointerPress:
							record(store.MacroEvent{Down: true, Code: btn, Mouse: true})
						case ui.PointerRelease:
							record(store.MacroEvent{Down: false, Code: btn, Mouse: true})
						}
					}).
					Children(func() {
						ui.Text(func() string {
							if recording.Get() {
								return a.t("recordHere")
							}
							return a.t("tc_macro_key_list")
						}).Style(s.TextColor(s.Palette.TextMuted))
					})
				ui.Watch(recording.Get, func(on, _ bool) {
					if on {
						last = time.Now()
						area.Focus()
					}
				})

				// The events.
				ui.Column().Style(s.Gap(4), s.MaxHeight(360), s.Overflow(s.Clip)).Children(func() {
					ui.ScrollView().Style(s.MaxHeight(360)).Children(func() {
						ui.DynamicOn(evRev.Get, func(int) {
							for i, e := range mc.Events {
								a.eventRow(mc, i, e, selRow, changed)
							}
						})
					})
				})
				a.insertRow(insert, addDelay)
			})
		})
	})
}

func (a *App) eventRow(mc *store.Macro, i int, e store.MacroEvent, selRow *ui.Signal[int], changed func()) {
	delay := ui.NewSignal(float64(e.Delay))
	ui.Watch(delay.Get, func(v, _ float64) {
		if i < len(mc.Events) && int(v) != mc.Events[i].Delay {
			mc.Events[i].Delay = int(v)
			a.changed(wMacros)
		}
	})
	ui.Row().Style(row, s.Padding(5, 10), s.Radius(8), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
		if selRow.Get() == i {
			return s.Background(s.Palette.Accent.Alpha(0.16))
		}
		return s.Hover(s.Background(s.Palette.SurfaceHover))
	})).OnClick(func() { selRow.Set(i) }).Children(func() {
		ui.Text(fmt.Sprintf("%d", i+1)).Style(muted, s.Width(26))
		ui.Text(func() string {
			if e.Down {
				return "↓ " + a.t("down")
			}
			return "↑ " + a.t("up")
		}()).Style(s.Width(80), s.When(e.Down, s.TextColor(s.Palette.Accent)))
		ui.Text(a.eventName(e)).Style(grow, s.FontWeight(s.Medium))
		ui.Text(a.t("delay")).Style(muted)
		ui.NumberInput(delay, 0, 65535, 10).Style(s.Width(96))
		ui.Text(a.t("ms")).Style(muted)
		ui.Button("✕").OnClick(func() {
			mc.Events = append(mc.Events[:i], mc.Events[i+1:]...)
			selRow.Set(-1)
			changed()
		})
	})
}

// insertRow inserts keys, mouse buttons and delays.
func (a *App) insertRow(insert func(...store.MacroEvent), addDelay func(int)) {
	key := ui.NewSignal("A")
	var names []string
	byName := map[string]byte{}
	for _, u := range kb.Usages() {
		n := kb.UsageName(u)
		if _, dup := byName[n]; !dup {
			names = append(names, n)
			byName[n] = u
		}
	}
	for _, u := range []byte{0xE0, 0xE1, 0xE2, 0xE3, 0xE4, 0xE5, 0xE6, 0xE7} {
		n := kb.UsageName(u)
		names = append(names, n)
		byName[n] = u
	}
	delay := ui.NewSignal(50.0)
	ui.Row().Style(rowWrap, s.Gap(10), s.PaddingTop(6)).Children(func() {
		ui.Text(a.t("tc_macro_loop")).Style(muted)
		ui.Select(key, names).Style(s.MinWidth(110))
		ui.Button(a.t("insertKey")).OnClick(func() {
			u := int(byName[key.Peek()])
			insert(store.MacroEvent{Down: true, Code: u, Delay: 10}, store.MacroEvent{Down: false, Code: u, Delay: 10})
		})
		if kb.LoadConfig().MacroHasMsKey != 0 {
			ui.MenuButton(a.t("insertMouse"), func(mn *ui.Menu) {
				for _, b := range []int{1, 2, 4} {
					mn.Item(a.t(mouseNames[b])).OnClick(func() {
						insert(store.MacroEvent{Down: true, Code: b, Mouse: true, Delay: 10}, store.MacroEvent{Down: false, Code: b, Mouse: true, Delay: 10})
					})
				}
			})
		}
		ui.NumberInput(delay, 1, 65535, 10).Style(s.Width(96))
		// A delay is the wait after an event: it goes on the event chosen.
		ui.Button(a.t("insertDelay")).OnClick(func() { addDelay(int(delay.Peek())) })
	})
}

// deleteMacro removes macro i, and the keys that play it, from every
// profile; the keys playing later macros follow them.
func (a *App) deleteMacro(i int) {
	if i < 0 || i >= len(a.data.Macros) {
		return
	}
	a.data.Macros = append(a.data.Macros[:i], a.data.Macros[i+1:]...)
	for _, ms := range a.data.Keyboards {
		for _, p := range ms.Profiles {
			for _, layer := range p.Layers {
				for k, v := range layer {
					e := kb.EntryOf(v)
					if e[0] != kb.KindMacro {
						continue
					}
					switch {
					case int(e[3]) == i:
						delete(layer, k)
					case int(e[3]) > i:
						e[3]--
						layer[k] = e.Uint32()
					}
				}
			}
		}
	}
	a.changed(wMacros | wLayer0 | wLayer1 | wLayer2 | wLayer3)
}

func (a *App) exportMacros() {
	ms := append([]store.Macro(nil), a.data.Macros...)
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: a.win, Title: a.pt("export"), DefaultPath: "macros.kzzi.json",
			Filters: []mygo.FileFilter{{Name: "KZZI macros", Extensions: []string{"json"}}}})
		if err != nil || path == "" {
			return
		}
		if filepath.Ext(path) == "" {
			path += ".json"
		}
		err = store.ExportMacros(ms, path)
		a.post(func() {
			if err != nil {
				a.c.Toast(fmt.Sprintf(a.pt("error"), err))
			} else {
				a.c.Toast(a.pt("saved"))
			}
		})
	}()
}

func (a *App) importMacros(rev *ui.Signal[int]) {
	maxMacros, _ := a.macroLimits()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: a.pt("import"),
			Filters: []mygo.FileFilter{{Name: "KZZI macros", Extensions: []string{"json"}}}})
		if err != nil || len(paths) == 0 {
			return
		}
		ms, err := store.ImportMacros(paths[0])
		a.post(func() {
			if err != nil {
				a.c.Toast(fmt.Sprintf(a.pt("error"), err))
				return
			}
			for _, m := range ms {
				if len(a.data.Macros) >= maxMacros {
					a.c.Toast(a.pt("tc_macro_msg21"))
					break
				}
				a.data.Macros = append(a.data.Macros, m)
			}
			rev.Set(rev.Peek() + 1)
			a.changed(wMacros)
		})
	}()
}
