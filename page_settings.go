package main

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"kzzirgb/internal/kb"
	"kzzirgb/internal/store"
	"kzzirgb/internal/update"
)

func (a *App) settingsPage() {
	a.appSettings()
	if m := a.model.Peek(); m != nil {
		a.keyboardSettings(m, a.prof())
	}
	a.maintenance()
}

// setting shows a row of a settings card.
func setting(name string, fn func()) {
	ui.Row().Style(row, s.MinHeight(36)).Children(func() {
		ui.Text(name).Style(s.Width(170), s.NoShrink(true))
		ui.Row().Style(row, grow).Children(fn)
	})
}

func (a *App) appSettings() {
	langs := []string{"sc", "en"}
	lang := ui.NewSignal(max(slices.Index(langs, a.data.Language), 0))
	ui.Watch(lang.Get, func(v, _ int) {
		if langs[v] != a.data.Language {
			a.data.Language = langs[v]
			a.changed(0)
			a.lang.Set(langs[v])
			a.setUpTray()
		}
	})
	themesList := []string{"system", "dark", "light"}
	theme := ui.NewSignal(max(slices.Index(themesList, a.data.Theme), 0))
	ui.Watch(theme.Get, func(v, _ int) {
		if themesList[v] != a.data.Theme {
			a.data.Theme = themesList[v]
			a.theme.Set(themesList[v])
			a.changed(0)
		}
	})
	login := ui.NewSignal(mygo.App.OpenAtLogin())
	ui.Watch(login.Get, func(v, _ bool) {
		if v != mygo.App.OpenAtLogin() {
			if err := mygo.App.SetOpenAtLogin(v); err != nil {
				a.c.Toast(fmt.Sprintf(a.pt("error"), err))
			}
		}
	})
	tray := ui.NewSignal(a.data.Tray)
	ui.Watch(tray.Get, func(v, _ bool) {
		if v != a.data.Tray {
			a.data.Tray = v
			a.changed(0)
		}
	})
	ui.Column().Style(card).Children(func() {
		ui.Text(a.t("secApp")).Style(cardT)
		setting(a.t("lang"), func() { ui.Segmented(lang, "简体中文", "English") })
		setting(a.t("theme"), func() { ui.Segmented(theme, a.t("themeSystem"), a.t("themeDark"), a.t("themeLight")) })
		setting(a.t("autostart"), func() { ui.Switch(login, "") })
		setting(a.t("toTray"), func() { ui.Switch(tray, "") })
	})
}

func (a *App) keyboardSettings(m *kb.Model, p *store.Profile) {
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(a.t("kbSettings")).Style(cardT, grow)
			ui.Text(p.Name).Style(muted)
		})
		// Debounce: the names of its levels are office and game.
		if len(m.DebounceUI) > 1 {
			deb := ui.NewSignal(min(max(p.Debounce, 0), len(m.DebounceUI)-1))
			ui.Watch(deb.Get, func(v, _ int) {
				if v != p.Debounce {
					p.Debounce = v
					a.changed(wSettings)
				}
			})
			var names []string
			for _, v := range m.DebounceUI {
				if v == 1 || v == 2 {
					names = append(names, a.t(fmt.Sprintf("tc_adv_str%d", 36+v)))
				} else {
					names = append(names, fmt.Sprint(v))
				}
			}
			setting(a.t("debounce"), func() { ui.Segmented(deb, names...) })
		}
		// Sleep.
		var opts []string
		for _, v := range store.SleepChoices {
			if v == 0 {
				opts = append(opts, a.t("tc_adv_str29"))
			} else {
				opts = append(opts, fmt.Sprintf(a.t("minutes"), v))
			}
		}
		cur := slices.Index(store.SleepChoices, p.Sleep)
		if cur < 0 {
			cur = 2
		}
		sleep := ui.NewSignal(opts[cur])
		ui.Watch(sleep.Get, func(v, _ string) {
			if i := slices.Index(opts, v); i >= 0 && store.SleepChoices[i] != p.Sleep {
				p.Sleep = store.SleepChoices[i]
				a.changed(wSettings | wLighting)
			}
		})
		setting(a.t("tc_adv_str23"), func() { ui.Select(sleep, opts).Style(s.MinWidth(160)) })

		// The Tap layer.
		if m.HasLayer(3) {
			tap := ui.NewSignal(p.TapLayer)
			tapTime := ui.NewSignal(float64(p.TapTime * 10))
			ui.Watch(tap.Get, func(v, _ bool) {
				if v != p.TapLayer {
					p.TapLayer = v
					a.changed(wSettings | wLayer3)
				}
			})
			ui.Watch(tapTime.Get, func(v, _ float64) {
				if n := int(v) / 10; n != p.TapTime {
					p.TapTime = n
					a.changed(wSettings)
				}
			})
			setting(a.t("tap"), func() { ui.Switch(tap, "") })
			setting(a.t("tapTime"), func() {
				ui.StepSlider(tapTime, 50, 1000, 10).Style(s.Width(260)).Disabled(func() bool { return !tap.Get() })
				ui.Text(func() string { return fmt.Sprintf("%d %s", int(tapTime.Get()), a.t("ms")) }).Style(muted)
			})
		}
		// The knob.
		if m.KnobIndex > 0 {
			knob := ui.NewSignal(min(max(p.Knob, 0), 3))
			ui.Watch(knob.Get, func(v, _ int) {
				if v != p.Knob {
					p.Knob = v
					a.changed(wSettings)
				}
			})
			setting(a.t("knob"), func() {
				ui.Segmented(knob, a.t("tc_knob1"), a.t("tc_knob2"), a.t("tc_knob3"), a.t("tc_knob4"))
			})
		}
		if m.ShowAutoDetect {
			auto := ui.NewSignal(p.AutoOS)
			ui.Watch(auto.Get, func(v, _ bool) {
				if v != p.AutoOS {
					p.AutoOS = v
					a.changed(wSettings)
				}
			})
			setting(a.t("tc_adv_str35"), func() { ui.Switch(auto, "") })
		}
		if url := kb.LoadConfig().TouchWeb; url != "" && m.Fw != 0 {
			setting(a.t("touchpad"), func() {
				ui.Button(a.t("tc_adv_str43")).OnClick(func() { a.c.OpenURL(url) })
			})
		}
	})
}

func (a *App) maintenance() {
	checking := ui.NewSignal(false)
	result := ui.NewSignal("")
	fwURL := ui.NewSignal("")
	drvURL := ui.NewSignal("")

	check := func() {
		checking.Set(true)
		result.Set("")
		fwURL.Set("")
		drvURL.Set("")
		cfg := kb.LoadConfig()
		m := a.model.Peek()
		release := ""
		if a.kbd != nil {
			release = fmt.Sprintf("%04X", a.kbd.Info.Release)
		}
		go func() {
			info, err := update.Check(context.Background(), cfg.UpdateURL)
			a.post(func() {
				checking.Set(false)
				if err != nil {
					result.Set(a.pt("tc_adv_str32") + ": " + err.Error())
					return
				}
				var lines []string
				if info.Driver != "" {
					lines = append(lines, fmt.Sprintf(a.pt("drvVersion"), info.Driver))
					drvURL.Set(info.DriverURL)
				}
				switch fw, ok := info.Firmware[pidOf(m)]; {
				case m == nil:
				case !ok || fw.Version == "":
					lines = append(lines, a.pt("fwNone"))
				case release != "" && update.Newer(fw.Version, release):
					lines = append(lines, fmt.Sprintf(a.pt("fwNew"), fw.Version, release))
					fwURL.Set(fw.URL)
				default:
					lines = append(lines, fmt.Sprintf(a.pt("fwLatest"), release))
				}
				result.Set(strings.Join(lines, "\n"))
			})
		}()
	}
	resetting := ui.NewSignal(false)

	ui.Column().Style(card).Children(func() {
		ui.Text(a.t("maintenance")).Style(cardT)
		setting(a.t("checkUpdate"), func() {
			ui.Button(func() string {
				if checking.Get() {
					return a.t("checking")
				}
				return a.t("checkUpdate")
			}).Disabled(checking.Get).OnClick(check)
			ui.Show(checking.Get, func() { ui.Spinner() })
		})
		ui.Show(func() bool { return result.Get() != "" }, func() {
			ui.Column().Style(s.Gap(8), s.PaddingLeft(170)).Children(func() {
				ui.Text(result.Get).Style(muted)
				ui.Row().Style(row).Children(func() {
					ui.Show(func() bool { return fwURL.Get() != "" }, func() {
						ui.PrimaryButton(a.t("tc_adv_str24")).OnClick(func() { a.c.OpenURL(fwURL.Peek()) })
					})
					ui.Show(func() bool { return drvURL.Get() != "" }, func() {
						ui.Button(a.t("tc_adv_str22")).OnClick(func() { a.c.OpenURL(drvURL.Peek()) })
					})
				})
			})
		})
		setting(a.t("factory"), func() {
			ui.Button(a.t("factory")).Style(dangerBtn).Disabled(func() bool { return a.connected.Get() == "" || a.model.Get() == nil || a.model.Get().Fw == 0 }).
				OnClick(func() { resetting.Set(true) })
		})
		setting(a.t("about"), func() {
			ui.Text(a.t("aboutText")).Style(muted)
		})
	})

	ui.Dialog(resetting, func(panel ui.Element) {
		panel.Style(s.Width(400), s.Gap(14), s.Padding(20))
		ui.Text(a.t("factory")).Style(cardT)
		ui.Text(a.t("tc_msg6")).Style(muted)
		ui.Row().Style(row, s.Justify(s.End)).Children(func() {
			ui.Button(a.t("cancel")).OnClick(func() { resetting.Set(false) })
			ui.PrimaryButton(a.t("factory")).Style(s.Background(s.Palette.Danger)).OnClick(func() {
				resetting.Set(false)
				if k := a.kbd; k != nil {
					a.run(k.FactoryReset)
				}
			})
		})
	})
}

func pidOf(m *kb.Model) uint16 {
	if m == nil {
		return 0
	}
	return m.PID
}
