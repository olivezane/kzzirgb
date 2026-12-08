package main

import (
	"image/color"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"kzzirgb/internal/device"
	"kzzirgb/internal/kb"
)

// kbOpts says what a keyboard view shows and does.
type kbOpts struct {
	// Lights gives the colours of the keys at t seconds, nil for none.
	Lights  func(t float64) *device.Colors
	Animate bool // repaint every frame
	// Selected and Marked say which keys show chosen, and which carry a dot.
	Selected func(idx int) bool
	Marked   func(idx int) bool
	// OnClick runs as a key is clicked; OnBox, if set, as keys are chosen by
	// dragging a box over them, add when Ctrl or Shift is held.
	OnClick func(idx int)
	OnBox   func(keys []int, add bool)
	// Deps reads what the view shows, which repaints it when that changes.
	Deps func()
}

// keyboard shows the picture of model m's keyboard, with its keys lit and
// chosen as o says.
func (a *App) keyboard(m *kb.Model, o kbOpts) ui.Element {
	bmp := a.picture(m)
	bw, bh := float32(846), float32(392)
	if bmp != nil {
		w, h := bmp.Size()
		bw, bh = float32(w), float32(h)
	}
	var (
		el        ui.Element
		box       ui.Rect // the element's size, at 0, 0
		hover     = -1
		dragging  bool
		boxing    bool
		x0, y0    float32
		x1, y1    float32
		pressedOn = -1
		start     = time.Now()
	)
	// place gives where the picture is drawn, its offset and scale.
	place := func(r ui.Rect) (ox, oy, sc float32) {
		sc = min(r.W/bw, r.H/bh)
		return r.X + (r.W-bw*sc)/2, r.Y + (r.H-bh*sc)/2, sc
	}
	rectOf := func(k *kb.Key, ox, oy, sc float32) ui.Rect {
		return ui.Rect{X: ox + float32(k.Rect.Min.X)*sc, Y: oy + float32(k.Rect.Min.Y)*sc,
			W: float32(k.Rect.Dx()) * sc, H: float32(k.Rect.Dy()) * sc}
	}
	hit := func(x, y float32) int {
		ox, oy, sc := place(box)
		for i := range m.Keys {
			k := &m.Keys[i]
			if k.Rect.Empty() {
				continue
			}
			if rectOf(k, ox, oy, sc).Contains(ui.Point{X: x, Y: y}) {
				return k.Index
			}
		}
		return -1
	}
	inBox := func() []int {
		ox, oy, sc := place(box)
		sel := ui.Rect{X: min(x0, x1), Y: min(y0, y1), W: abs32(x1 - x0), H: abs32(y1 - y0)}
		var out []int
		for i := range m.Keys {
			k := &m.Keys[i]
			if !k.Rect.Empty() && !rectOf(k, ox, oy, sc).Intersect(sel).Empty() {
				out = append(out, k.Index)
			}
		}
		return out
	}

	el = ui.Box().Style(s.Width(s.Fill), s.MaxWidth(940), s.AlignSelf(s.Center), s.AspectRatio(bw/bh), s.Radius(14), s.Background(kbBg),
		s.Overflow(s.Clip), s.Cursor(s.CursorPointer)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			box = ui.Rect{W: r.W, H: r.H}
			ox, oy, sc := place(r)
			img := ui.Rect{X: ox, Y: oy, W: bw * sc, H: bh * sc}
			if bmp != nil {
				p.Image(bmp, img, ui.FillBox)
			}
			th := p.Theme()
			rad := 6 * sc
			var lights *device.Colors
			if o.Lights != nil {
				lights = o.Lights(time.Since(start).Seconds())
			}
			if lights != nil {
				p.Fill(img, s.RGBA(0, 0, 0, 0.3), 0)
			}
			for i := range m.Keys {
				k := &m.Keys[i]
				if k.Rect.Empty() || k.Index < 0 || k.Index >= device.Keys {
					continue
				}
				kr := rectOf(k, ox, oy, sc)
				if lights != nil {
					if c := lights[k.Index]; c.R|c.G|c.B != 0 {
						col := lit(c)
						p.Shadow(kr, rad, 0, 0, 10*sc+4, 0, col.Alpha(0.75))
						p.Fill(kr, col.Alpha(0.34), rad)
						p.Border(kr, col, max(1.2, 2*sc), rad)
					}
				}
				if o.Selected != nil && o.Selected(k.Index) {
					p.Fill(kr, th.Accent.Alpha(0.28), rad)
					p.Border(inset(kr, -2), th.Accent, 2.5, rad+2)
				} else if k.Index == hover {
					p.Border(kr, s.RGBA(255, 255, 255, 0.7), 1.5, rad)
				}
				if o.Marked != nil && o.Marked(k.Index) {
					d := max(5, 9*sc)
					p.Fill(ui.Rect{X: kr.X + kr.W - d - 3*sc, Y: kr.Y + 3*sc, W: d, H: d}, s.Hex("#f5b544"), d/2)
				}
			}
			if boxing {
				b := ui.Rect{X: r.X + min(x0, x1), Y: r.Y + min(y0, y1), W: abs32(x1 - x0), H: abs32(y1 - y0)}
				p.Fill(b, th.Accent.Alpha(0.14), 4)
				p.Border(b, th.Accent, 1.5, 4)
			}
			if o.Animate {
				p.AnimationFrameRate(30)
			}
		}).
		OnPointerMove(func(x, y float32) {
			if dragging {
				return
			}
			if h := hit(x, y); h != hover {
				hover = h
				el.Repaint()
			}
		}).
		OnHover(func(in bool) {
			if !in && hover != -1 {
				hover = -1
				el.Repaint()
			}
		}).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				dragging, boxing = true, false
				x0, y0, x1, y1 = ev.X, ev.Y, ev.X, ev.Y
				pressedOn = hit(ev.X, ev.Y)
			case ui.PointerMove:
				if !dragging {
					return
				}
				x1, y1 = ev.X, ev.Y
				if o.OnBox != nil && (abs32(x1-x0) > 6 || abs32(y1-y0) > 6) {
					boxing = true
				}
				if boxing {
					el.Repaint()
				}
			case ui.PointerRelease, ui.PointerCancel:
				if !dragging {
					return
				}
				dragging = false
				add := ev.Mods&(ui.Ctrl|ui.Shift|ui.Super) != 0
				if boxing {
					boxing = false
					if ev.Kind == ui.PointerRelease {
						o.OnBox(inBox(), add)
					}
					el.Repaint()
					return
				}
				if ev.Kind == ui.PointerRelease && pressedOn >= 0 && pressedOn == hit(ev.X, ev.Y) && o.OnClick != nil {
					o.OnClick(pressedOn)
					el.Repaint()
				}
			}
		})
	if o.Deps != nil {
		ui.Effect(func() {
			o.Deps()
			el.Repaint()
		})
	}
	return el
}

// lit brightens a key colour as light does: dim colours still show.
func lit(c color.RGBA) s.Color {
	m := max(c.R, c.G, c.B)
	if m == 0 {
		return s.RGB(0, 0, 0)
	}
	f := 0.35 + 0.65*float32(m)/255
	k := f * 255 / float32(m)
	return s.RGB(uint8(float32(c.R)*k), uint8(float32(c.G)*k), uint8(float32(c.B)*k))
}

func inset(r ui.Rect, d float32) ui.Rect {
	return ui.Rect{X: r.X + d, Y: r.Y + d, W: r.W - 2*d, H: r.H - 2*d}
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// toStyle and fromStyle convert colours.
func toStyle(c color.RGBA) s.Color   { return s.RGB(c.R, c.G, c.B) }
func fromStyle(c s.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }
