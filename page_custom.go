package main

import (
	"fmt"
	"image/color"
	"maps"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"kzzirgb/internal/device"
	"kzzirgb/internal/fx"
	"kzzirgb/internal/kb"
	"kzzirgb/internal/store"
)

// keyGroups are the sets of keys offered at a click, by the virtual keys of
// their keys.
var keyGroups = []struct {
	text string
	in   func(vk int) bool
}{
	{"letters", func(vk int) bool { return vk >= 0x41 && vk <= 0x5A }},
	{"numbers", func(vk int) bool { return vk >= 0x30 && vk <= 0x39 }},
	{"fkeys", func(vk int) bool { return vk >= 0x70 && vk <= 0x87 || vk == 0x1B }},
	{"arrows", func(vk int) bool { return vk >= 0x25 && vk <= 0x28 }},
	{"numpad", func(vk int) bool { return vk >= 0x60 && vk <= 0x6F || vk == 0x90 || vk == kb.VKNumEnter }},
	{"modKeys", func(vk int) bool {
		return vk >= 0x10 && vk <= 0x12 || vk >= 0xA0 && vk <= 0xA5 || vk == 0x5B || vk == 0x5C || vk == kb.VKFn || vk == 0x14
	}},
}

func groupKeys(m *kb.Model, in func(vk int) bool) []int {
	var out []int
	for _, k := range m.Keys {
		if !k.Rect.Empty() && in(k.VK) {
			out = append(out, k.Index)
		}
	}
	return out
}

func allKeys(m *kb.Model) []int {
	return groupKeys(m, func(int) bool { return true })
}

// selection is a set of keys in a signal.
type selection struct{ *ui.Signal[map[int]bool] }

func newSelection() selection { return selection{ui.NewSignalFunc(map[int]bool{}, nil)} }

func (sl selection) has(i int) bool { return sl.Peek()[i] }
func (sl selection) keys() []int    { return slices.Sorted(maps.Keys(sl.Peek())) }
func (sl selection) set(keys []int, add bool) {
	m := map[int]bool{}
	if add {
		m = maps.Clone(sl.Peek())
	}
	for _, k := range keys {
		m[k] = true
	}
	sl.Set(m)
}
func (sl selection) toggle(k int) {
	m := maps.Clone(sl.Peek())
	if m[k] {
		delete(m, k)
	} else {
		m[k] = true
	}
	sl.Set(m)
}

// groupButtons chooses sets of keys.
func (a *App) groupButtons(m *kb.Model, sel selection) {
	ui.Row().Style(rowWrap, s.Gap(8)).Children(func() {
		ui.Button(a.t("tc_adv_str3")).OnClick(func() { sel.set(allKeys(m), false) })
		for _, g := range keyGroups {
			if keys := groupKeys(m, g.in); len(keys) > 0 {
				ui.Button(a.t(g.text)).OnClick(func() { sel.set(keys, false) })
			}
		}
		for i := range m.GameGroups {
			if keys := m.GameGroupKeys(i); len(keys) > 0 {
				ui.Button(fmt.Sprintf(a.t("game"), i+1)).OnClick(func() { sel.set(keys, false) })
			}
		}
		ui.Button(a.t("clearSel")).OnClick(func() { sel.Set(map[int]bool{}) })
		ui.Text(func() string { return fmt.Sprintf(a.t("selected"), len(sel.Get())) }).Style(muted)
	})
}

// brushRow chooses a colour.
func (a *App) brushRow(brush *ui.Signal[s.Color]) {
	ui.Row().Style(rowWrap, s.Gap(8)).Children(func() {
		ui.ColorWell(brush)
		for _, c := range presetColors {
			ui.Box().Style(sw(24), s.Background(toStyle(c)), s.Cursor(s.CursorPointer)).OnClick(func() { brush.Set(toStyle(c)) })
		}
	})
}

func (a *App) customPage() {
	m, p := a.model.Peek(), a.prof()
	ce := customEffect(m)
	sel := newSelection()
	brush := ui.NewSignal(s.Hex("#ff2d55"))
	mode := ui.NewSignal(1) // 0 choose keys, 1 paint
	var colors device.Colors

	paint := func(keys []int, c color.RGBA) {
		for _, k := range keys {
			if c.R|c.G|c.B == 0 {
				delete(p.Custom, k)
			} else {
				p.Custom[k] = store.Color(c)
			}
		}
		if ce >= 0 && p.Effect != ce {
			p.Effect = ce
			a.stopLive(p)
		}
		a.changed(wLighting | wSettings)
	}

	ui.Column().Style(card).Children(func() {
		ui.Row().Style(rowWrap, s.Gap(12)).Children(func() {
			ui.Segmented(mode, a.t("choose"), a.t("paint"))
			ui.Spacer()
			ui.Text(a.t("selectKeys")).Style(muted)
		})
		a.keyboard(m, kbOpts{
			Lights: func(float64) *device.Colors {
				for i := range colors {
					colors[i] = color.RGBA{}
				}
				for k, c := range p.Custom {
					if k >= 0 && k < device.Keys {
						colors[k] = c.RGBA()
					}
				}
				return &colors
			},
			Selected: sel.has,
			OnClick: func(idx int) {
				if mode.Peek() == 1 {
					paint([]int{idx}, fromStyle(brush.Peek()))
				} else {
					sel.toggle(idx)
				}
			},
			OnBox: func(keys []int, add bool) {
				if mode.Peek() == 1 {
					paint(keys, fromStyle(brush.Peek()))
				} else {
					sel.set(keys, add)
				}
			},
			Deps: func() { sel.Get(); a.edits.Get() },
		})
	})
	ui.Column().Style(card, s.Gap(14)).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(a.t("color")).Style(label)
			a.brushRow(brush)
		})
		ui.Row().Style(row, s.Align(s.Start)).Children(func() {
			ui.Text(a.t("selectKeys")).Style(label, s.PaddingTop(6))
			ui.Column().Style(s.Gap(10), grow).Children(func() {
				a.groupButtons(m, sel)
				ui.Row().Style(rowWrap, s.Gap(8)).Children(func() {
					ui.PrimaryButton(a.t("fill")).Disabled(func() bool { return len(sel.Get()) == 0 }).
						OnClick(func() { paint(sel.keys(), fromStyle(brush.Peek())) })
					ui.Button(a.t("tc_adv_str40")).Disabled(func() bool { return len(sel.Get()) == 0 }).
						OnClick(func() { paint(sel.keys(), color.RGBA{}) })
					ui.Button(a.t("allOff")).OnClick(func() { paint(allKeys(m), color.RGBA{}) })
				})
			})
		})
		if ce >= 0 {
			ui.Show(func() bool { a.edits.Get(); return p.Effect != ce }, func() {
				ui.Row().Style(row).Children(func() {
					ui.Text(a.t("customHint")).Style(muted, grow)
					ui.PrimaryButton(a.t("saveToKb")).OnClick(func() { paint(nil, color.RGBA{}) })
				})
			})
		}
	})
}

// --- live effects ---

func (a *App) realtimeKinds() []string {
	var out []string
	for i := 1; i <= 9; i++ {
		out = append(out, a.t("tc_custom"+strconv.Itoa(i)))
	}
	return out
}

func (a *App) realtimePage() {
	m, p := a.model.Peek(), a.prof()
	cur := ui.NewSignal(max(p.RealtimeActive, 0))
	sel := newSelection()
	rev := ui.NewSignal(0) // the effects were added or removed

	edited := func() {
		if p.RealtimeActive == cur.Peek() {
			a.updateLive()
		}
		a.changed(0)
	}
	lay := fx.NewLayout(m)
	var rt *fx.Realtime
	var rtKey [2]int
	var out device.Colors
	last := 0.0
	lights := func(t float64) *device.Colors {
		i := cur.Peek()
		if i < 0 || i >= len(p.Realtime) {
			return nil
		}
		if k := [2]int{i, a.edits.Peek()}; rt == nil || k != rtKey {
			rtKey = k
			rt = &fx.Realtime{Layers: p.Realtime[i].FxLayers()}
		}
		rt.Render(lay, t, max(t-last, 0), &out)
		last = t
		return &out
	}

	ui.Column().Style(card).Children(func() {
		ui.Row().Style(rowWrap, s.Gap(12)).Children(func() {
			ui.Text(a.t("rtHint")).Style(muted, grow)
		})
		a.keyboard(m, kbOpts{Lights: lights, Animate: true, Selected: sel.has,
			OnClick: sel.toggle, OnBox: sel.set, Deps: func() { sel.Get() }})
		a.groupButtons(m, sel)
	})

	ui.DynamicOn(func() [2]int { return [2]int{rev.Get(), cur.Get()} }, func(k [2]int) {
		ui.Column().Style(card).Children(func() {
			ui.Row().Style(rowWrap, s.Gap(8)).Children(func() {
				for i, r := range p.Realtime {
					ui.Box().Style(s.When(i == k[1], chipOn), s.When(i != k[1], chip)).OnClick(func() { cur.Set(i) }).Children(func() {
						ui.Row().Style(row, s.Gap(6)).Children(func() {
							if i == p.RealtimeActive {
								ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(s.Palette.Success))
							}
							ui.Text(r.Name)
						})
					})
				}
				ui.Button("+ " + a.t("newEffect")).OnClick(func() {
					p.Realtime = append(p.Realtime, store.Realtime{
						Name:   fmt.Sprintf(a.pt("effectName"), len(p.Realtime)+1),
						Layers: []store.RealtimeLayer{{Kind: fx.Rainbow, Mix: true, Speed: 0.5, Color: store.Color{R: 255, B: 80, A: 255}}},
					})
					cur.Set(len(p.Realtime) - 1)
					rev.Set(rev.Peek() + 1)
					a.changed(0)
				})
			})
			i := k[1]
			if i >= len(p.Realtime) {
				if len(p.Realtime) == 0 {
					ui.Text(a.t("noEffect")).Style(muted)
				}
				return
			}
			r := &p.Realtime[i]
			name := ui.NewSignal(r.Name)
			ui.Watch(name.Get, func(v, _ string) {
				if v != r.Name && v != "" {
					r.Name = v
					a.changed(0)
				}
			})
			ui.Row().Style(row).Children(func() {
				ui.TextInput(name).Style(s.Width(220))
				ui.Spacer()
				ui.Dynamic(func() {
					a.edits.Get()
					if p.RealtimeActive == i && a.streaming.Get() {
						ui.Badge(a.t("running"))
						ui.Button(a.t("stop")).OnClick(func() {
							p.RealtimeActive = -1
							a.updateLive()
							a.changed(0)
						})
					} else {
						ui.PrimaryButton(a.t("start")).OnClick(func() {
							p.RealtimeActive = i
							p.Music = false
							a.updateLive()
							a.changed(0)
						})
					}
				})
				ui.Button(a.t("delete")).Style(dangerBtn).OnClick(func() {
					p.Realtime = append(p.Realtime[:i], p.Realtime[i+1:]...)
					switch {
					case p.RealtimeActive == i:
						p.RealtimeActive = -1
						a.updateLive()
					case p.RealtimeActive > i:
						p.RealtimeActive--
					}
					cur.Set(max(0, i-1))
					rev.Set(rev.Peek() + 1)
					a.changed(0)
				})
			})
			ui.Text(a.t("layers")).Style(cardT)
			for li := range r.Layers {
				a.layerRow(r, li, sel, edited, func() { rev.Set(rev.Peek() + 1) })
			}
			ui.Row().Style(row).Children(func() {
				ui.Button("+ " + a.t("addLayer")).OnClick(func() {
					r.Layers = append(r.Layers, store.RealtimeLayer{Kind: fx.Static, Color: store.Color{G: 160, B: 255, A: 255}, Speed: 0.5, Keys: sel.keys()})
					rev.Set(rev.Peek() + 1)
					edited()
				})
			})
		})
	})
}

// layerRow edits layer li of a live effect.
func (a *App) layerRow(r *store.Realtime, li int, sel selection, edited, rebuilt func()) {
	ly := &r.Layers[li]
	kinds := a.realtimeKinds()
	kind := ui.NewSignal(kinds[min(max(ly.Kind, 0), len(kinds)-1)])
	col := ui.NewSignal(toStyle(ly.Color.RGBA()))
	mix := ui.NewSignal(ly.Mix)
	speed := ui.NewSignal(ly.Speed)
	ui.Watch(kind.Get, func(v, _ string) {
		if i := slices.Index(kinds, v); i >= 0 && i != ly.Kind {
			ly.Kind = i
			edited()
		}
	})
	ui.Watch(col.Get, func(v, _ s.Color) {
		if c := store.Color(fromStyle(v)); c != ly.Color {
			ly.Color = c
			edited()
		}
	})
	ui.Watch(mix.Get, func(v, _ bool) {
		if v != ly.Mix {
			ly.Mix = v
			edited()
		}
	})
	ui.Watch(speed.Get, func(v, _ float64) {
		if v != ly.Speed {
			ly.Speed = v
			edited()
		}
	})
	ui.Row().Style(rowWrap, s.Gap(12), s.Padding(10, 12), s.Radius(10), s.Background(s.Palette.Surface)).Children(func() {
		ui.Text(fmt.Sprintf("%d", li+1)).Style(s.FontWeight(s.Bold), s.Width(16))
		ui.Select(kind, kinds).Style(s.MinWidth(130))
		ui.ColorWell(col)
		ui.Switch(mix, a.t("mix"))
		ui.Text(a.t("speed")).Style(muted)
		ui.Slider(speed, 0, 1).Style(s.Width(120))
		ui.Text(func() string {
			a.edits.Get()
			if len(ly.Keys) == 0 {
				return a.t("keysAll")
			}
			return fmt.Sprintf(a.t("selected"), len(ly.Keys))
		}).Style(muted)
		ui.Button(a.t("useSelected")).OnClick(func() {
			ly.Keys = sel.keys()
			edited()
		})
		ui.Button(a.t("keysAll")).OnClick(func() {
			ly.Keys = nil
			edited()
		})
		ui.Spacer()
		ui.Button("✕").Tooltip(a.t("delete")).OnClick(func() {
			r.Layers = append(r.Layers[:li], r.Layers[li+1:]...)
			rebuilt()
			edited()
		})
	})
}
