package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"kzzirgb/internal/device"
	"kzzirgb/internal/fx"
	"kzzirgb/internal/store"
)

func (a *App) musicPage() {
	m, p := a.model.Peek(), a.prof()
	on := ui.NewSignal(p.Music)
	mode := ui.NewSignal(p.MusicMode)
	mixIdx := ui.NewSignal(0)
	if !p.MusicMix {
		mixIdx.Set(1)
	}
	col := ui.NewSignal(toStyle(p.MusicColor.RGBA()))
	gain := ui.NewSignal(p.MusicGain)
	auto := ui.NewSignal(p.MusicAutoGain)

	update := func() {
		a.updateLive()
		a.changed(0)
	}
	ui.Watch(on.Get, func(v, _ bool) {
		if v != p.Music {
			p.Music = v
			if v {
				p.RealtimeActive = -1
			}
			update()
		}
	})
	ui.Watch(mode.Get, func(v, _ int) {
		if v != p.MusicMode {
			p.MusicMode = v
			update()
		}
	})
	ui.Watch(mixIdx.Get, func(v, _ int) {
		if mix := v == 0; mix != p.MusicMix {
			p.MusicMix = mix
			update()
		}
	})
	ui.Watch(col.Get, func(v, _ s.Color) {
		if c := store.Color(fromStyle(v)); c != p.MusicColor {
			p.MusicColor = c
			if p.MusicMix {
				mixIdx.Set(1)
			}
			update()
		}
	})
	ui.Watch(gain.Get, func(v, _ float64) {
		if v != p.MusicGain {
			p.MusicGain = v
			update()
		}
	})
	ui.Watch(auto.Get, func(v, _ bool) {
		if v != p.MusicAutoGain {
			p.MusicAutoGain = v
			update()
		}
	})

	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Column().Style(s.Gap(2), grow).Children(func() {
				ui.Text(a.t("musicOn")).Style(cardT)
				ui.Text(a.t("tc_music3")).Style(muted)
			})
			ui.Switch(on, "")
		})
		ui.Show(func() bool { return a.audioErr.Get() != "" }, func() {
			ui.Text(func() string { return fmt.Sprintf(a.t("musicErr"), a.audioErr.Get()) }).Style(muted, s.TextColor(s.Palette.Danger))
		})
		a.keyboard(m, kbOpts{
			Lights: func(float64) *device.Colors {
				if !a.streaming.Peek() || !p.Music {
					return nil
				}
				return a.previewColors()
			},
			Animate: true,
		})
		a.spectrum(p)
	})

	ui.Column().Style(card).Children(func() {
		ui.Text(a.t("mode")).Style(cardT)
		ui.Row().Style(rowWrap, s.Gap(10)).Children(func() {
			for i := 0; i < fx.MusicModes; i++ {
				ui.Column().Style(s.Dynamic(func() s.Attr {
					if mode.Get() == i {
						return tileOn
					}
					return tile
				}), s.Width(150), s.Align(s.Start)).OnClick(func() { mode.Set(i) }).Children(func() {
					ui.Text(a.t(fmt.Sprintf("tc_music_mode%d", i+1))).Style(s.FontSize(12.5))
				})
			}
		})
	})

	ui.Column().Style(card, s.Gap(14)).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(a.t("color")).Style(label)
			ui.Segmented(mixIdx, a.t("tc_music5"), a.t("tc_music4"))
			ui.ColorWell(col)
		})
		ui.Row().Style(row).Children(func() {
			ui.Text(a.t("tc_music2")).Style(label)
			ui.Slider(gain, 0.2, 5).Style(grow, s.MaxWidth(360)).Disabled(auto.Get)
			ui.Text(func() string { return fmt.Sprintf("×%.1f", gain.Get()) }).Style(muted, s.Width(44))
			ui.Switch(auto, a.t("autoGain"))
		})
	})
}

// spectrum draws the loudness of the sound by frequency.
func (a *App) spectrum(p *store.Profile) {
	const bands = 40
	var el ui.Element
	ui.Box().Ref(&el).Style(s.Width(s.Fill), s.Height(90), s.Radius(10), s.Background(kbBg)).Draw(func(pt *ui.Painter, r ui.Rect) {
		if !a.streaming.Peek() || !p.Music {
			return
		}
		b := a.analyzer.Bands(bands, p.MusicGain, p.MusicAutoGain)
		w := (r.W - 16) / bands
		for i, v := range b {
			h := float32(min(max(v, 0), 1)) * (r.H - 16)
			c := fx.HSV(float64(i)/bands*0.8, 0.85, 1)
			if !p.MusicMix {
				c = p.MusicColor.RGBA()
			}
			pt.Fill(ui.Rect{X: r.X + 8 + float32(i)*w + 1, Y: r.Y + r.H - 8 - h, W: w - 2, H: max(h, 2)}, toStyle(c), 2)
		}
		pt.AnimationFrameRate(30)
	})
	ui.Effect(func() {
		a.streaming.Get()
		a.edits.Get()
		el.Repaint()
	})
}
