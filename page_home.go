package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"kzzirgb/internal/device"
	"kzzirgb/internal/store"
)

func (a *App) homePage() {
	m := a.model.Peek()
	ui.Column().Style(card, s.Padding(0), s.Gap(0), s.Overflow(s.Clip), s.Background(kbBg)).Children(func() {
		a.keyboard(m, kbOpts{Lights: a.currentLights(), Animate: true})
		ui.Row().Style(row, s.Padding(16, 18), s.Gap(28), s.Wrap(true)).Children(func() {
			fact := func(k string, v func() string) {
				ui.Column().Style(s.Gap(3)).Children(func() {
					ui.Text(a.t(k)).Style(muted)
					ui.Text(v).Style(s.FontWeight(s.Semibold))
				})
			}
			fact("model", func() string { return fmt.Sprintf("%s  ·  PID %04X", m.Name, m.PID) })
			fact("firmware", func() string {
				a.connected.Get()
				if a.kbd != nil {
					return fmt.Sprintf("%04X", a.kbd.Info.Release)
				}
				return "—"
			})
			fact("protocol", func() string {
				if m.Fw != 0 {
					return a.t("g5")
				}
				return a.t("legacy")
			})
			fact("effect", func() string {
				a.edits.Get()
				if p := a.prof(); p != nil {
					if a.streaming.Get() {
						if p.Music {
							return a.t("music")
						}
						return a.t("realtime")
					}
					return a.effectName(m, p.Effect)
				}
				return ""
			})
			ui.Spacer()
			a.devicePicker()
		})
	})
	a.profilesCard()
}

// devicePicker chooses among the keyboards connected.
func (a *App) devicePicker() {
	ui.Dynamic(func() {
		list := a.found.Get()
		cur := a.connected.Get()
		if len(list) < 2 {
			ui.Row().Style(row, s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(9), s.Height(9), s.Radius(5), s.When(cur != "", s.Background(s.Palette.Success)), s.When(cur == "", s.Background(s.Palette.TextMuted)))
				if cur != "" {
					ui.Text(a.t("connected"))
				} else {
					ui.Text(a.t("disconnected")).Style(muted)
				}
			})
			return
		}
		label := a.t("disconnected")
		for _, f := range list {
			if f.Info.Path == cur {
				label = f.Model.Name
			}
		}
		ui.MenuButton(label, func(mn *ui.Menu) {
			for _, f := range list {
				mn.Item(fmt.Sprintf("%s (%04X)", f.Model.Name, f.Model.PID)).Radio(f.Info.Path == cur).OnClick(func() { a.connect(f) })
			}
		})
	})
}

func (a *App) profilesCard() {
	renaming := ui.NewSignal(false)
	name := ui.NewSignal("")
	target := -1
	deleting := ui.NewSignal(false)

	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(a.t("profiles")).Style(cardT, grow)
			ui.Button(a.t("import")).OnClick(a.importProfile)
			ui.Button(a.t("newProfile")).OnClick(func() {
				ms, m := a.models(), a.model.Peek()
				ms.Profiles = append(ms.Profiles, store.NewProfile(m, fmt.Sprintf(a.pt("profileN"), len(ms.Profiles)+1)))
				a.changed(0)
			})
		})
		ui.Dynamic(func() {
			a.edits.Get()
			ms := a.models()
			for i, p := range ms.Profiles {
				on := i == ms.Current
				ui.Row().Style(row, s.Padding(10, 12), s.Radius(10), s.Background(s.Palette.Surface),
					s.When(on, s.BorderWidth(1.5), s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.1)))).Children(func() {
					ui.Text(fmt.Sprintf("%d", i+1)).Style(s.Width(26), s.Height(26), s.Radius(13), s.Background(s.Palette.Accent.Alpha(0.2)),
						s.TextAlign(s.Center), s.Align(s.Center), s.Justify(s.Center), s.FontWeight(s.Bold), s.FontSize(12))
					ui.Text(p.Name).Style(grow, s.FontWeight(s.Medium))
					if on {
						ui.Badge(a.t("inUse"))
					} else {
						ui.Button(a.t("use")).OnClick(func() { a.useProfile(i) })
					}
					ui.MenuButton("•••", func(mn *ui.Menu) {
						mn.Item(a.t("rename")).OnClick(func() {
							target = i
							name.Set(p.Name)
							renaming.Set(true)
						})
						mn.Item(a.t("duplicate")).OnClick(func() {
							cp := cloneProfile(p)
							cp.Name = p.Name + " 2"
							ms.Profiles = append(ms.Profiles, cp)
							a.changed(0)
						})
						mn.Item(a.t("export")).OnClick(func() { a.exportProfile(p) })
						mn.Item(a.t("restoreProf")).OnClick(func() { a.restoreProfile(i) })
						mn.Separator()
						mn.Item(a.t("delete")).Disabled(len(ms.Profiles) <= 1).Danger().OnClick(func() {
							target = i
							deleting.Set(true)
						})
					})
				})
			}
		})
	})

	ui.Dialog(renaming, func(panel ui.Element) {
		panel.Style(s.Width(360), s.Gap(14), s.Padding(20))
		ui.Text(a.t("rename")).Style(cardT)
		ui.TextInput(name).OnSubmit(func() { a.renameProfile(target, name.Peek()); renaming.Set(false) }).Label(a.t("name"))
		ui.Row().Style(row, s.Justify(s.End)).Children(func() {
			ui.Button(a.t("cancel")).OnClick(func() { renaming.Set(false) })
			ui.PrimaryButton(a.t("ok")).OnClick(func() { a.renameProfile(target, name.Peek()); renaming.Set(false) })
		})
	})
	ui.Dialog(deleting, func(panel ui.Element) {
		panel.Style(s.Width(380), s.Gap(14), s.Padding(20))
		ui.Text(func() string {
			if ms := a.models(); target >= 0 && target < len(ms.Profiles) {
				return fmt.Sprintf(a.t("deleteAsk"), ms.Profiles[target].Name)
			}
			return ""
		}).Style(cardT)
		ui.Row().Style(row, s.Justify(s.End)).Children(func() {
			ui.Button(a.t("cancel")).OnClick(func() { deleting.Set(false) })
			ui.PrimaryButton(a.t("delete")).Style(s.Background(s.Palette.Danger)).OnClick(func() {
				deleting.Set(false)
				a.deleteProfile(target)
			})
		})
	})
}

func (a *App) renameProfile(i int, name string) {
	ms := a.models()
	name = strings.TrimSpace(name)
	if i < 0 || i >= len(ms.Profiles) || name == "" {
		return
	}
	ms.Profiles[i].Name = name
	a.changed(0)
	a.profKey.Set(a.profKey.Peek() + 1) // the header shows the name
}

func (a *App) deleteProfile(i int) {
	ms := a.models()
	if i < 0 || i >= len(ms.Profiles) || len(ms.Profiles) <= 1 {
		return
	}
	ms.Profiles = append(ms.Profiles[:i], ms.Profiles[i+1:]...)
	switch {
	case ms.Current == i:
		ms.Current = 0
		a.reloaded()
		return
	case ms.Current > i:
		ms.Current--
	}
	a.changed(0)
}

func (a *App) restoreProfile(i int) {
	ms, m := a.models(), a.model.Peek()
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{Parent: a.win, Type: mygo.MessageQuestion,
			Message: a.pt("restoreProf"), Detail: a.pt("restoreAsk"), Buttons: []string{a.pt("cancel"), a.pt("restoreProf")},
			DefaultButton: 1, CancelButton: 0})
		if err != nil || res.Button != 1 {
			return
		}
		a.post(func() {
			if i >= len(ms.Profiles) {
				return
			}
			np := store.NewProfile(m, ms.Profiles[i].Name)
			np.Realtime = ms.Profiles[i].Realtime
			ms.Profiles[i] = np
			if i == ms.Current {
				a.reloaded()
			} else {
				a.changed(0)
			}
		})
	}()
}

func (a *App) exportProfile(p *store.Profile) {
	cp := cloneProfile(p)
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: a.win, Title: a.pt("export"), DefaultPath: cp.Name + ".kzzi.json",
			Filters: []mygo.FileFilter{{Name: "KZZI profile", Extensions: []string{"json"}}}})
		if err != nil || path == "" {
			return
		}
		if filepath.Ext(path) == "" {
			path += ".json"
		}
		err = store.ExportProfile(cp, path)
		a.post(func() {
			if err != nil {
				a.c.Toast(fmt.Sprintf(a.pt("error"), err))
			} else {
				a.c.Toast(a.pt("saved"))
			}
		})
	}()
}

func (a *App) importProfile() {
	m := a.model.Peek()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: a.pt("import"),
			Filters: []mygo.FileFilter{{Name: "KZZI profile", Extensions: []string{"json"}}}})
		if err != nil || len(paths) == 0 {
			return
		}
		p, err := store.ImportProfile(paths[0], m)
		a.post(func() {
			if err != nil {
				a.c.Toast(fmt.Sprintf(a.pt("error"), err))
				return
			}
			if a.model.Peek() != m {
				return
			}
			ms := a.models()
			ms.Profiles = append(ms.Profiles, p)
			ms.Current = len(ms.Profiles) - 1
			a.reloaded()
		})
	}()
}

func cloneProfile(p *store.Profile) *store.Profile {
	b, _ := json.Marshal(p)
	var cp store.Profile
	_ = json.Unmarshal(b, &cp)
	return &cp
}

// currentLights gives the lights the keyboard shows: the live effect's, or
// an imitation of its own effect.
func (a *App) currentLights() func(t float64) *device.Colors {
	hw := a.hwPreview()
	return func(t float64) *device.Colors {
		if a.streaming.Peek() {
			return a.previewColors()
		}
		return hw(t)
	}
}
