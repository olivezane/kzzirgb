// Package fx draws the software light effects: the music effects and the
// real-time effects the keyboard shows while the app streams them.
package fx

import (
	"image/color"
	"math"
	"math/rand"

	"kzzirgb/internal/device"
	"kzzirgb/internal/kb"
)

// Layout is where the keys are, from the keyboard picture, scaled to 0..1.
type Layout struct {
	Keys  []Pos
	Model *kb.Model
	byIdx map[int]Pos
	eff   map[string]kb.Effect
}

// Pos is the centre of a key.
type Pos struct {
	Index int
	X, Y  float64
}

// NewLayout reads the key positions of a model.
func NewLayout(m *kb.Model) *Layout {
	l := &Layout{Model: m, byIdx: map[int]Pos{}, eff: map[string]kb.Effect{}}
	var x0, y0, x1, y1 = math.MaxFloat64, math.MaxFloat64, 0.0, 0.0
	for _, k := range m.Keys {
		if k.Rect.Empty() || k.Index < 0 || k.Index >= device.Keys {
			continue
		}
		cx, cy := float64(k.Rect.Min.X+k.Rect.Max.X)/2, float64(k.Rect.Min.Y+k.Rect.Max.Y)/2
		x0, y0, x1, y1 = min(x0, cx), min(y0, cy), max(x1, cx), max(y1, cy)
		l.Keys = append(l.Keys, Pos{k.Index, cx, cy})
	}
	w, h := max(x1-x0, 1), max(y1-y0, 1)
	for i := range l.Keys {
		l.Keys[i].X = (l.Keys[i].X - x0) / w
		l.Keys[i].Y = (l.Keys[i].Y - y0) / h
		l.byIdx[l.Keys[i].Index] = l.Keys[i]
	}
	return l
}

// Effect reads a key group file of the model once.
func (l *Layout) Effect(name string) kb.Effect {
	if e, ok := l.eff[name]; ok {
		return e
	}
	e := l.Model.LoadEffect(name)
	l.eff[name] = e
	return e
}

// HSV makes a colour from hue (0..1), saturation and value.
func HSV(h, s, v float64) color.RGBA {
	h = h - math.Floor(h)
	i := int(h * 6)
	f := h*6 - float64(i)
	p, q, t := v*(1-s), v*(1-f*s), v*(1-(1-f)*s)
	var r, g, b float64
	switch i % 6 {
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
	return color.RGBA{uint8(r * 255), uint8(g * 255), uint8(b * 255), 255}
}

// Scale dims a colour.
func Scale(c color.RGBA, f float64) color.RGBA {
	f = min(max(f, 0), 1)
	return color.RGBA{uint8(float64(c.R) * f), uint8(float64(c.G) * f), uint8(float64(c.B) * f), 255}
}

func hueOf(c color.RGBA) float64 {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	mx, mn := max(r, g, b), min(r, g, b)
	d := mx - mn
	if d == 0 {
		return 0
	}
	var h float64
	switch mx {
	case r:
		h = math.Mod((g-b)/d, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h / 6
}

// ---- real-time effects ----

// Kinds of real-time effects, in the order of tc_custom1-9.
const (
	Static = iota
	Stars
	Snow
	Breath
	Spring
	Rainbow
	Wave
	Wheel
	Off
	numKinds
)

// Layer is a real-time effect on a set of keys.
type Layer struct {
	Kind  int
	Keys  []int // key indexes; empty for every key
	Color color.RGBA
	Mix   bool    // rainbow colours
	Speed float64 // 0..1
}

// Realtime renders layers, the later on top of the earlier.
type Realtime struct {
	Layers []Layer
	state  map[int]*twinkle
}

type twinkle struct {
	life [device.Keys]float64
	hue  [device.Keys]float64
}

// Render draws the effect at time t (seconds).
func (r *Realtime) Render(l *Layout, t, dt float64, out *device.Colors) {
	if r.state == nil {
		r.state = map[int]*twinkle{}
	}
	for li, ly := range r.Layers {
		speed := 0.25 + 1.5*ly.Speed
		keys := ly.Keys
		if len(keys) == 0 {
			for _, p := range l.Keys {
				keys = append(keys, p.Index)
			}
		}
		base := ly.Color
		hue0 := hueOf(base)
		colorAt := func(h float64) color.RGBA {
			if ly.Mix {
				return HSV(h, 1, 1)
			}
			return base
		}
		switch ly.Kind {
		case Static:
			for _, k := range keys {
				p := l.byIdx[k]
				out[k] = colorAt(p.X)
			}
		case Off:
			for _, k := range keys {
				out[k] = color.RGBA{A: 255}
			}
		case Breath:
			v := 0.5 - 0.5*math.Cos(t*speed*2)
			for _, k := range keys {
				out[k] = Scale(colorAt(hue0+t*0.05), v)
			}
		case Rainbow:
			for _, k := range keys {
				p := l.byIdx[k]
				out[k] = HSV(p.X*0.8+p.Y*0.2-t*speed*0.3, 1, 1)
			}
		case Wave:
			for _, k := range keys {
				p := l.byIdx[k]
				v := 0.5 + 0.5*math.Sin((p.X-t*speed*0.6)*2*math.Pi*1.5)
				out[k] = Scale(colorAt(p.X-t*0.1), v*v)
			}
		case Spring:
			for _, k := range keys {
				p := l.byIdx[k]
				d := math.Hypot((p.X-0.5)*2, (p.Y-0.5)*0.8)
				out[k] = HSV(d-t*speed*0.4, 1, 0.4+0.6*(0.5+0.5*math.Sin((d-t*speed*0.5)*12)))
			}
		case Wheel:
			for _, k := range keys {
				p := l.byIdx[k]
				a := math.Atan2((p.Y-0.5)*0.4, p.X-0.5)/(2*math.Pi) + 0.5
				if ly.Mix {
					out[k] = HSV(a+t*speed*0.3, 1, 1)
				} else {
					v := math.Mod(a+t*speed*0.3, 1)
					out[k] = Scale(base, v*v)
				}
			}
		case Stars, Snow:
			st := r.state[li]
			if st == nil {
				st = &twinkle{}
				r.state[li] = st
			}
			for _, k := range keys {
				st.life[k] = max(st.life[k]-dt*speed*0.8, 0)
			}
			if ly.Kind == Stars {
				for n := 0; n < len(keys)/20+1; n++ {
					if rand.Float64() < dt*speed*4 {
						k := keys[rand.Intn(len(keys))]
						st.life[k], st.hue[k] = 1, rand.Float64()
					}
				}
				for _, k := range keys {
					c := base
					if ly.Mix {
						c = HSV(st.hue[k], 1, 1)
					}
					out[k] = Scale(c, st.life[k])
				}
			} else {
				// Flakes fall from the top row down, each column on its own.
				for n := 0; n < 2; n++ {
					if rand.Float64() < dt*speed*3 {
						st.hue[rand.Intn(device.Keys)] = t // start time per column slot
					}
				}
				for _, k := range keys {
					p := l.byIdx[k]
					col := int(p.X * 15)
					start := st.hue[col]
					y := (t - start) * speed * 0.8
					v := 0.0
					if start > 0 && math.Abs(y-p.Y) < 0.2 {
						v = 1 - math.Abs(y-p.Y)/0.2
					}
					c := base
					if ly.Mix {
						c = HSV(p.X, 0.3, 1)
					}
					out[k] = Scale(c, v)
				}
			}
		}
	}
}

// ---- music effects ----

// Music modes, tc_music_mode1-10.
const MusicModes = 10

// Music renders the music effects from frequency bands.
type Music struct {
	Mode  int // 0..9
	Mix   bool
	Color color.RGBA
	hist  [][]float64
	beat  float64
	level float64
	phase float64
}

// Render draws mode m for bands (each 0..1).
func (m *Music) Render(l *Layout, bands []float64, t, dt float64, out *device.Colors) {
	for i := range out {
		out[i] = color.RGBA{A: 255}
	}
	lvl := 0.0
	for _, b := range bands {
		lvl += b
	}
	lvl /= float64(max(len(bands), 1))
	bass := 0.0
	if len(bands) > 2 {
		bass = (bands[0] + bands[1] + bands[2]) / 3
	}
	if bass > m.beat*1.3 && bass > 0.3 {
		m.beat = bass
	} else {
		m.beat *= 1 - dt*3
	}
	m.level += (lvl - m.level) * min(dt*10, 1)
	m.phase += dt * (0.2 + m.level*2)
	col := func(h float64) color.RGBA {
		if m.Mix {
			return HSV(h, 1, 1)
		}
		return m.Color
	}
	setGroup := func(keys []int, c color.RGBA) {
		for _, k := range keys {
			if k >= 0 && k < device.Keys {
				out[k] = c
			}
		}
	}
	// bars lights the steps of each column of a key group file by a band.
	bars := func(name string, fromCentre bool) {
		e := l.Effect(name)
		n := len(e)
		for i, step := range e {
			bi := i
			if fromCentre {
				bi = int(math.Abs(float64(i)-float64(n-1)/2) * 2)
			}
			v := bands[min(bi*len(bands)/max(n, 1), len(bands)-1)]
			lit := int(math.Round(v * float64(len(step))))
			for g := 0; g < lit; g++ {
				setGroup(step[g], col(float64(g)/float64(len(step))*0.6+float64(i)/float64(n)*0.4))
			}
		}
	}
	rings := func(name string) {
		e := l.Effect(name)
		reach := m.level * float64(len(e)) * 1.4
		for i, step := range e {
			v := min(max(reach-float64(i), 0), 1)
			for _, g := range step {
				setGroup(g, Scale(col(float64(i)/float64(len(e))+m.phase*0.2), v))
			}
		}
	}
	switch m.Mode {
	case 0: // 音频舞动 - soft bars
		bars("audiobar", false)
		for i := range out {
			out[i] = Scale(out[i], 0.7)
		}
	case 1: // 光芒万丈 - rings from the centre
		rings("flower")
	case 2: // 齐头并进 - everything with the loudness
		for _, p := range l.Keys {
			out[p.Index] = Scale(col(p.X*0.3+m.phase*0.3), m.level*1.5)
		}
	case 3: // 光场变化 - columns coloured by the voice range
		e := l.Effect("stream_h")
		for i, step := range e {
			v := bands[min(i*len(bands)/max(len(e), 1), len(bands)-1)]
			for _, g := range step {
				setGroup(g, Scale(col(float64(i)/float64(len(e))+v*0.3), v))
			}
		}
	case 4: // 音波起伏 - a scrolling history of the loudness
		e := l.Effect("audiobar")
		m.hist = append([][]float64{{m.level}}, m.hist...)
		if len(m.hist) > len(e) {
			m.hist = m.hist[:len(e)]
		}
		for i, step := range e {
			v := 0.0
			if i < len(m.hist) {
				v = m.hist[len(m.hist)-1-i][0] * 1.6
			}
			lit := int(math.Round(min(v, 1) * float64(len(step))))
			for g := 0; g < lit; g++ {
				setGroup(step[g], col(float64(i)/float64(len(e))))
			}
		}
	case 5: // 乱花谜眼 - random keys
		for _, p := range l.Keys {
			if rand.Float64() < m.level*1.2 {
				out[p.Index] = col(rand.Float64())
			}
		}
	case 6: // 欢乐鼓声 - groups flash on the beat
		e := l.Effect("happy")
		for i, step := range e {
			for gi, g := range step {
				v := m.beat * (1 - float64(gi)/float64(len(step)+1))
				setGroup(g, Scale(col(float64(i)*0.3+m.phase), v*1.3))
			}
		}
	case 7: // 激情飞扬 - rainbow rings
		e := l.Effect("flower")
		for i, step := range e {
			for _, g := range step {
				setGroup(g, Scale(HSV(float64(i)/float64(len(e))-m.phase, 1, 1), 0.2+m.level*1.5))
			}
		}
	case 8: // 伸缩自如 - bars from the centre out
		bars("stream_h", true)
	case 9: // 金蛇郎君 - a snake around the wheel
		e := l.Effect("wheel_unit")
		if len(e) == 0 {
			e = l.Effect("stream_h")
		}
		n := len(e)
		head := math.Mod(m.phase*4, float64(max(n, 1)))
		length := 2 + m.level*float64(n)*0.8
		for i, step := range e {
			d := math.Mod(head-float64(i)+float64(n), float64(n))
			if d < length {
				for _, g := range step {
					setGroup(g, Scale(col(float64(i)/float64(n)), 1-d/length))
				}
			}
		}
	}
}
