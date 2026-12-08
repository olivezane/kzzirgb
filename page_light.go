package main

import (
	"fmt"
	"image/color"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"kzzirgb/internal/device"
	"kzzirgb/internal/fx"
	"kzzirgb/internal/kb"
	"kzzirgb/internal/store"
)

// presetColors are the colours offered at a click.
var presetColors = []color.RGBA{
	{255, 0, 0, 255}, {255, 110, 0, 255}, {255, 220, 0, 255}, {0, 255, 60, 255}, {0, 230, 255, 255},
	{0, 80, 255, 255}, {150, 0, 255, 255}, {255, 0, 170, 255}, {255, 255, 255, 255},
}

// effectKinds says which live effect imitates a keyboard effect, by its
// Chinese name, for the preview.
var effectKinds = map[string]int{
	"常亮模式": fx.Static, "常亮": fx.Static, "呼吸模式": fx.Breath, "呼吸": fx.Breath,
	"梦幻彩虹": fx.Rainbow, "流光溢彩": fx.Rainbow, "霓虹": fx.Rainbow,
	"一触即发": fx.Stars, "繁星点点": fx.Stars, "如影随形": fx.Stars, "踏雪无痕": fx.Snow, "雨中漫步": fx.Snow,
	"彩虹轮盘": fx.Wheel, "旋转风车": fx.Wheel, "旋转风暴": fx.Wheel,
	"涟漪扩散": fx.Spring, "花开富贵": fx.Spring, "七彩瀑布": fx.Spring,
	"关闭": fx.Off,
}

// hwLayer is the live effect that imitates the profile's keyboard effect.
func (a *App) hwLayer(m *kb.Model, i int, md store.Mode) fx.Layer {
	name := strings.TrimSpace(a.tables("sc")[effectID(m, i)])
	kind, ok := effectKinds[name]
	if !ok {
		kind = fx.Wave
	}
	sp := 0.5
	if n := m.SpeedSteps(); n > 1 {
		sp = 0.15 + 0.85*float64(md.Speed)/float64(n-1)
	}
	return fx.Layer{Kind: kind, Color: md.Color.RGBA(), Mix: md.Mix, Speed: sp}
}

func effectID(m *kb.Model, i int) string {
	if m.Fw != 0 {
		return fmt.Sprintf("tc_eft%d", i+1)
	}
	return fmt.Sprintf("tc_led_mode%d", i+1)
}

// hwPreview gives an imitation of the profile's keyboard effect.
func (a *App) hwPreview() func(t float64) *device.Colors {
	type key struct {
		m    *kb.Model
		eff  int
		md   store.Mode
		edit int
	}
	var (
		k     key
		rt    *fx.Realtime
		lay   *fx.Layout
		out   device.Colors
		lastT float64
	)
	return func(t float64) *device.Colors {
		m, p := a.model.Peek(), a.prof()
		if m == nil || p == nil || p.Effect >= len(p.Modes) {
			return nil
		}
		md := p.Modes[p.Effect]
		nk := key{m, p.Effect, md, a.edits.Peek()}
		if nk != k || rt == nil {
			if lay == nil || lay.Model != m {
				lay = fx.NewLayout(m)
			}
			k = nk
			rt = &fx.Realtime{Layers: []fx.Layer{a.hwLayer(m, p.Effect, md)}}
		}
		if device.IsCustomEffect(m, p.Effect) {
			for i := range out {
				out[i] = color.RGBA{}
			}
			for i, c := range p.Custom {
				if i >= 0 && i < device.Keys {
					out[i] = c.RGBA()
				}
			}
		} else {
			rt.Render(lay, t, max(t-lastT, 0), &out)
		}
		lastT = t
		f := 1.0
		if n := m.BrightnessSteps(); n > 1 {
			f = float64(md.Brightness) / float64(n-1)
		}
		if f < 1 {
			for i := range out {
				out[i] = fx.Scale(out[i], f)
			}
		}
		return &out
	}
}

// stopLive turns the live effects off, for the keyboard's own.
func (a *App) stopLive(p *store.Profile) {
	if p.Music || p.RealtimeActive >= 0 {
		p.Music = false
		p.RealtimeActive = -1
		a.updateLive()
	}
}

func (a *App) lightingPage() {
	m, p := a.model.Peek(), a.prof()
	eff := ui.NewSignal(p.Effect)

	ui.Column().Style(card, s.Padding(0), s.Overflow(s.Clip), s.Background(kbBg)).Children(func() {
		a.keyboard(m, kbOpts{Lights: a.currentLights(), Animate: true})
	})
	ui.Show(a.streaming.Get, func() {
		ui.Row().Style(card, row, s.Background(s.Palette.Warning.Alpha(0.12)), s.BorderColor(s.Palette.Warning.Alpha(0.5))).Children(func() {
			ui.Text(a.t("rtHint")).Style(grow)
			ui.Button(a.t("stop")).OnClick(func() { a.stopLive(p); a.changed(wLighting) })
		})
	})

	ui.Column().Style(card).Children(func() {
		ui.Text(a.t("effect")).Style(cardT)
		ui.Row().Style(rowWrap, s.Gap(10)).Children(func() {
			for i, o := range m.LedOpts {
				if !o.Available {
					continue
				}
				ui.Column().Style(s.Dynamic(func() s.Attr {
					if eff.Get() == i {
						return tileOn
					}
					return tile
				}), s.Width(128)).OnClick(func() {
					eff.Set(i)
					p.Effect = i
					a.stopLive(p)
					a.changed(wLighting | wSettings)
				}).Children(func() {
					a.effectSwatch(m, i)
					ui.Text(a.effectName(m, i)).Style(s.FontSize(12.5), s.SingleLine(true))
				})
			}
		})
	})

	ui.DynamicOn(eff.Get, func(e int) { a.effectSettings(m, p, e) })
}

// effectSwatch draws a small picture of an effect.
func (a *App) effectSwatch(m *kb.Model, i int) {
	name := strings.TrimSpace(a.tables("sc")[effectID(m, i)])
	kind, ok := effectKinds[name]
	if !ok {
		kind = fx.Wave
	}
	if device.IsCustomEffect(m, i) {
		kind = -1
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(34), s.Radius(8)).Draw(func(p *ui.Painter, r ui.Rect) {
		switch kind {
		case fx.Off:
			p.Fill(r, s.Hex("#202230"), 8)
		case fx.Static:
			p.FillGradient(r, ui.LinearGradient{From: s.Hex("#ff3b5c"), To: s.Hex("#ff3b5c").Alpha(0.6), Angle: 90}, 8)
		case fx.Breath:
			p.FillGradient(r, ui.LinearGradient{From: s.Hex("#202230"), To: s.Hex("#22d3ee"), Angle: 90, Stops: []ui.GradientStop{
				{Color: s.Hex("#202230"), At: 0}, {Color: s.Hex("#22d3ee"), At: 0.5}, {Color: s.Hex("#202230"), At: 1}}}, 8)
		case fx.Stars, fx.Snow:
			p.Fill(r, s.Hex("#151726"), 8)
			for j, c := range []string{"#ffffff", "#7c5cff", "#22d3ee", "#ffd166", "#ff4d6d", "#ffffff"} {
				x := r.X + r.W*float32(j*37%100)/100
				y := r.Y + r.H*float32((j*53+20)%80)/100
				p.Fill(ui.Rect{X: x, Y: y, W: 4, H: 4}, s.Hex(c), 2)
			}
		case fx.Wheel, fx.Spring:
			p.FillConicGradient(r, ui.ConicGradient{Stops: rainbowStops}, 8)
		case -1:
			for j := 0; j < 6; j++ {
				w := r.W / 6
				p.Fill(ui.Rect{X: r.X + float32(j)*w, Y: r.Y, W: w + 0.5, H: r.H}, toStyle(presetColors[j*3%len(presetColors)]), 0)
			}
		default:
			p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: rainbowStops}, 8)
		}
	})
}

var rainbowStops = []ui.GradientStop{
	{Color: s.Hex("#ff3b5c"), At: 0}, {Color: s.Hex("#ffb020"), At: 0.2}, {Color: s.Hex("#3ee06b"), At: 0.4},
	{Color: s.Hex("#22d3ee"), At: 0.6}, {Color: s.Hex("#7c5cff"), At: 0.8}, {Color: s.Hex("#ff3b5c"), At: 1},
}

// effectSettings shows what can be set of effect e.
func (a *App) effectSettings(m *kb.Model, p *store.Profile, e int) {
	if e < 0 || e >= len(p.Modes) {
		return
	}
	md := &p.Modes[e]
	o := m.LedOpts[e]
	// Models without a table of options take every setting.
	if o == (kb.LedOpt{Available: true}) {
		o = kb.LedOpt{Available: true, Speed: true, Light: true, Random: true, ColorNum: true}
	}
	custom := device.IsCustomEffect(m, e)
	off := m.Fw != 0 && e == 18
	ui.Column().Style(card, s.Gap(16)).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(a.effectName(m, e)).Style(cardT, grow)
			if custom {
				ui.Button(a.t("editCustom")).OnClick(func() { a.page.Set("custom") })
			}
		})
		if off {
			ui.Text(a.t("noSetting")).Style(muted)
			return
		}
		if o.Light || custom {
			a.stepRow(a.t("brightness"), md.Brightness, m.BrightnessSteps(), func(v int) {
				md.Brightness = v
				a.changed(wLighting)
			})
		}
		if o.Speed && !custom {
			a.stepRow(a.t("speed"), md.Speed, m.SpeedSteps(), func(v int) {
				md.Speed = v
				a.changed(wLighting)
			})
		}
		if o.Direct != 0 && !custom {
			dir := ui.NewSignal(md.Direction)
			ui.Watch(dir.Get, func(v, _ int) {
				if v != md.Direction {
					md.Direction = v
					a.changed(wLighting)
				}
			})
			ui.Row().Style(row).Children(func() {
				ui.Text(a.t("direction")).Style(label)
				if o.Direct == 2 {
					ui.Segmented(dir, "↑", "↓")
				} else {
					ui.Segmented(dir, "←", "→")
				}
			})
		}
		if (o.ColorNum || o.Random) && !custom {
			a.colorRow(md, o)
		}
	})
}

// stepRow shows a slider of steps n, at v.
func (a *App) stepRow(name string, v, n int, set func(int)) {
	val := ui.NewSignal(float64(v))
	ui.Watch(val.Get, func(x, _ float64) {
		if int(x) != v {
			v = int(x)
			set(v)
		}
	})
	ui.Row().Style(row).Children(func() {
		ui.Text(name).Style(label)
		ui.StepSlider(val, 0, float64(max(n-1, 1)), 1).Style(grow, s.MaxWidth(420))
		ui.Text(func() string { return fmt.Sprintf("%d / %d", int(val.Get()), max(n-1, 1)) }).Style(muted, s.Width(52))
	})
}

// colorRow chooses the colour of an effect, or its rainbow.
func (a *App) colorRow(md *store.Mode, o kb.LedOpt) {
	mix := ui.NewSignal(md.Mix)
	col := ui.NewSignal(toStyle(md.Color.RGBA()))
	ui.Watch(mix.Get, func(v, _ bool) {
		if v != md.Mix {
			md.Mix = v
			a.changed(wLighting)
		}
	})
	ui.Watch(col.Get, func(v, _ s.Color) {
		if c := store.Color(fromStyle(v)); c != md.Color {
			md.Color = c
			if md.Mix {
				md.Mix = false
				mix.Set(false)
			}
			a.changed(wLighting)
		}
	})
	ui.Row().Style(row, s.Align(s.Start)).Children(func() {
		ui.Text(a.t("color")).Style(label, s.PaddingTop(4))
		ui.Column().Style(s.Gap(12)).Children(func() {
			if o.Random {
				ui.Switch(mix, a.t("mix"))
			}
			if o.ColorNum {
				ui.Row().Style(rowWrap, s.Gap(8)).Children(func() {
					ui.ColorWell(col)
					for _, c := range presetColors {
						ui.Box().Style(sw(24), s.Background(toStyle(c)), s.Cursor(s.CursorPointer)).
							OnClick(func() { col.Set(toStyle(c)) })
					}
				})
			}
		})
	})
}
