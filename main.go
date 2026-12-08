// KZZI RGB Keyboard is a driver for KZZI's RGB keyboards: their keys, macros,
// light effects, custom and live lighting and music lights, rewritten in Go
// with MyGo's native UI.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return // the app running shows itself
	}
	a := newApp()
	mygo.App.SetName("KZZI RGB")
	mygo.App.OnWindowAllClosed(func() {
		if !a.data.Tray {
			mygo.App.Quit()
		}
	})
	mygo.App.OnSecondInstance(func([]string, string) { a.show() })
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quit() })
	mygo.App.WhenReady(a.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *App) ready() {
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:     "KZZI RGB Keyboard",
		Width:     1240,
		Height:    820,
		MinWidth:  1000,
		MinHeight: 660,
		StateKey:  "main",
		Hidden:    mygo.App.WasOpenedAtLogin() && a.data.Tray,
		Content:   ui.View(a.view),
	})
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if a.quitting || !a.data.Tray || a.tray == nil {
			return
		}
		e.PreventDefault()
		a.win.Hide()
	})
	a.setUpTray()
}

func (a *App) show() {
	if a.win != nil {
		a.win.Show()
		a.win.Restore()
		a.win.Focus()
	}
}

// quit saves, and gives the keyboard its own lights back from the live
// effects.
func (a *App) quit() {
	a.quitting = true
	_ = a.data.Save()
	if a.live.Swap(nil) != nil && a.kbd != nil {
		if p, m := a.prof(), a.model.Peek(); p != nil && m != nil {
			time.Sleep(60 * time.Millisecond)
			_ = a.kbd.WriteLighting(p.Lighting(m))
		}
	}
	if a.tray != nil {
		a.tray.Destroy()
	}
}

func (a *App) setUpTray() {
	if a.tray == nil {
		t, err := mygo.NewTray(mygo.TrayOptions{Icon: trayIcon(), ToolTip: "KZZI RGB Keyboard"})
		if err != nil {
			log.Print("no tray icon: ", err)
			return
		}
		a.tray = t
		t.OnClick(func() { a.show() })
	}
	a.tray.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: a.pt("show"), Click: func(*mygo.MenuItem, *mygo.Window) { a.show() }},
		mygo.Separator(),
		{Label: a.pt("quit"), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.quitting = true
			mygo.App.Quit()
		}},
	}))
}

// trayIcon draws a key cap in the accent colour.
func trayIcon() []byte {
	const n = 32
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			// A rounded square with a ring of colour.
			dx := math.Max(math.Abs(float64(x)-15.5)-9, 0)
			dy := math.Max(math.Abs(float64(y)-15.5)-9, 0)
			d := math.Hypot(dx, dy)
			if d > 5.5 {
				continue
			}
			h := math.Atan2(float64(y)-15.5, float64(x)-15.5)/(2*math.Pi) + 0.5
			c := hsv(h, 0.75, 1)
			if d < 3.2 && math.Abs(float64(x)-15.5) < 10 && math.Abs(float64(y)-15.5) < 10 {
				c = color.NRGBA{0x1e, 0x20, 0x29, 255}
			}
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func hsv(h, sat, v float64) color.NRGBA {
	i := math.Floor(h * 6)
	f := h*6 - i
	p, q, t := v*(1-sat), v*(1-f*sat), v*(1-(1-f)*sat)
	var r, g, b float64
	switch int(i) % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	return color.NRGBA{uint8(r * 255), uint8(g * 255), uint8(b * 255), 255}
}

// --- the window ---

type pageKey struct {
	page, lang string
	model      any
	prof       int
}

func (a *App) view() {
	c := ui.Current()
	if a.c == nil {
		a.c = c
		a.start()
	}
	ui.Watch(a.theme.Get, func(t, _ string) { a.applyTheme(c, t) })
	ui.Shortcut(ui.Cmd, ui.KeyS, a.writeAll)

	ui.Row().Style(shell).Children(func() {
		ui.DynamicOn(a.lang.Get, func(string) { a.sidebar() })
		ui.Column().Style(mainCol).Children(func() {
			ui.DynamicOn(func() pageKey {
				return pageKey{a.page.Get(), a.lang.Get(), a.model.Get(), a.profKey.Get()}
			}, func(k pageKey) {
				a.header(k.page)
				ui.ScrollView().Style(scroll).Children(func() {
					ui.Column().Style(pageCol).Children(func() { a.pageBody(k.page) })
				})
			})
		})
	})
}

func (a *App) sidebar() {
	ui.Column().Style(sideCol).Children(func() {
		ui.Row().Style(brand).Children(func() {
			ui.Box().Style(s.Width(28), s.Height(28), s.Radius(8), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillConicGradient(r, ui.ConicGradient{Stops: []ui.GradientStop{
					{Color: s.Hex("#ff4d6d"), At: 0}, {Color: s.Hex("#7c5cff"), At: 0.33},
					{Color: s.Hex("#22d3ee"), At: 0.66}, {Color: s.Hex("#ff4d6d"), At: 1},
				}}, 8)
				p.Fill(inset(r, 6), s.Hex("#14151c"), 4)
			})
			ui.Text("KZZI RGB").Style(brandT)
		})
		ui.Sidebar(a.page, func() {
			ui.SidebarSection(a.t("secDevice"), nil, func() {
				ui.SidebarItem("home", icDevice, a.t("home"))
				ui.SidebarItem("keys", icKeys, a.t("keys"))
				ui.SidebarItem("macros", icMacro, a.t("macros"))
			})
			ui.SidebarSection(a.t("secLight"), nil, func() {
				ui.SidebarItem("lighting", icLight, a.t("lighting"))
				ui.SidebarItem("custom", icPalette, a.t("custom"))
				ui.SidebarItem("realtime", icSparkle, a.t("realtime"))
				ui.SidebarItem("music", icMusic, a.t("music"))
			})
			ui.SidebarSection(a.t("secApp"), nil, func() {
				ui.SidebarItem("settings", icSettings, a.t("settings"))
			})
		}).Style(s.Grow(1), s.Background(s.Transparent), s.Width(s.Fill))
		a.deviceBadge()
	})
}

// deviceBadge shows the keyboard connected at the foot of the sidebar.
func (a *App) deviceBadge() {
	ui.Column().Style(s.Padding(12), s.Gap(6), s.Radius(12), s.Background(cardBg), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		OnClick(func() { a.page.Set("home") }).Children(func() {
		ui.Row().Style(row, s.Gap(8)).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Dynamic(func() s.Attr {
				if a.connected.Get() != "" {
					return s.Background(s.Palette.Success)
				}
				return s.Background(s.Palette.TextMuted)
			}))
			ui.Text(func() string {
				if a.connected.Get() != "" {
					return a.t("connected")
				}
				return a.t("disconnected")
			}).Style(muted)
			ui.Spacer()
			ui.Show(func() bool { return a.busy.Get() > 0 }, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
		})
		ui.Text(func() string {
			if m := a.model.Get(); m != nil {
				return m.Name
			}
			return a.t("noDevice")
		}).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
	})
}

var pageTitles = map[string]string{"home": "home", "keys": "keys", "lighting": "lighting", "custom": "custom",
	"realtime": "realtime", "music": "music", "macros": "macros", "settings": "settings"}

func (a *App) header(page string) {
	ui.Row().Style(header).Children(func() {
		ui.Text(a.t(pageTitles[page])).Style(hTitle)
		if page == "settings" || page == "macros" || a.model.Peek() == nil {
			return
		}
		ms := a.models()
		ui.Text(a.t("profiles")).Style(muted)
		ui.MenuButton(ms.Profiles[ms.Current].Name, func(m *ui.Menu) {
			for i, p := range ms.Profiles {
				m.Item(p.Name).Radio(i == ms.Current).OnClick(func() { a.useProfile(i) })
			}
			m.Separator()
			m.Item(a.t("newProfile")).OnClick(func() { a.page.Set("home") })
		}).Style(s.MinWidth(150))
		ui.PrimaryButton(func() string {
			if a.busy.Get() > 0 {
				return a.t("syncing")
			}
			return a.t("sync")
		}).Disabled(func() bool { return a.connected.Get() == "" }).
			Tooltip("Ctrl+S").OnClick(a.writeAll)
	})
}

func (a *App) useProfile(i int) {
	ms := a.models()
	if ms == nil || i < 0 || i >= len(ms.Profiles) {
		return
	}
	ms.Current = i
	a.reloaded()
}

func (a *App) pageBody(page string) {
	m := a.model.Peek()
	if m == nil && page != "settings" && page != "macros" {
		a.emptyState()
		return
	}
	switch page {
	case "home":
		a.homePage()
	case "keys":
		a.keysPage()
	case "lighting":
		a.lightingPage()
	case "custom":
		a.customPage()
	case "realtime":
		a.realtimePage()
	case "music":
		a.musicPage()
	case "macros":
		a.macrosPage()
	case "settings":
		a.settingsPage()
	}
}

func (a *App) emptyState() {
	ui.Column().Style(card, s.Align(s.Center), s.Padding(48), s.Gap(14)).Children(func() {
		ui.Icon(icDevice).Style(s.Width(56), s.Height(56), s.TextColor(s.Palette.Accent))
		ui.Text(a.t("noDevice")).Style(s.FontSize(18), s.FontWeight(s.Semibold))
		ui.Text(a.t("noDeviceHint")).Style(muted, s.TextAlign(s.Center), s.MaxWidth(420))
		ui.Show(func() bool { return a.lastErr.Get() != "" }, func() {
			ui.Text(func() string { return fmt.Sprintf(a.t("error"), a.lastErr.Get()) }).Style(muted, s.TextColor(s.Palette.Danger))
		})
	})
}
