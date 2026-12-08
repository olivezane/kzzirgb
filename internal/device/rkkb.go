package device

import (
	"fmt"

	"kzzirgb/internal/kb"
)

// rkkb is the protocol of the older keyboards (no Fw in their layout): data
// goes in 65-byte feature reports [ID][packets][packet, from 1][62 bytes].
type rkkb struct {
	rid      byte
	lighting *Lighting
	settings Settings
}

const (
	rkPacketData = 62
	rkMacroSlots = 15
	rkMacroSize  = 128
)

func (p *rkkb) write(k *Keyboard, data []byte) error {
	n := (len(data) + rkPacketData - 1) / rkPacketData
	for i := 0; i < n; i++ {
		buf := make([]byte, 3+rkPacketData)
		buf[0], buf[1], buf[2] = p.rid, byte(n), byte(i+1)
		copy(buf[3:], data[i*rkPacketData:min((i+1)*rkPacketData, len(data))])
		if err := k.dev.SetFeature(buf); err != nil {
			return fmt.Errorf("packet %d: %w", i+1, err)
		}
		sleep(8)
	}
	return nil
}

func (p *rkkb) readConfig(*Keyboard) ([]byte, error) { return nil, ErrUnsupported }

// The older keyboards keep the sleep time with the lights.
func (p *rkkb) writeSettings(k *Keyboard, s Settings) error {
	p.settings = s
	if p.lighting != nil {
		return p.writeLighting(k, *p.lighting)
	}
	return nil
}

func (p *rkkb) writeLighting(k *Keyboard, l Lighting) error {
	p.lighting = &l
	m := k.Model
	s := l.Current()
	buf := make([]byte, 0x3C)
	buf[0], buf[1], buf[2], buf[3] = 0x02, 0x29, byte(HWEffect(m, l.Effect)), 0x01
	buf[4] = byte(s.Speed)
	bri := s.Brightness
	if bri >= 0 && bri < len(m.LightHW) {
		bri = m.LightHW[bri]
	}
	buf[5] = byte(bri)
	comp := [3]byte{s.Color.R, s.Color.G, s.Color.B}
	for c := 0; c < 3; c++ {
		buf[6+m.RGBIndex[c]%3] = comp[c]
	}
	if s.Mix {
		buf[9] = 1
	}
	sl := p.settings.Sleep
	if sl == 4 {
		sl = 5
	}
	buf[10] = byte(sl)
	if err := p.write(k, buf); err != nil {
		return err
	}
	sleep(50)
	if !IsCustomEffect(m, l.Effect) {
		return nil
	}
	col := make([]byte, 0x17D)
	col[0], col[1], col[2] = 0x03, 0x7E, 0x01
	for key, c := range l.Custom {
		comp := [3]byte{c.R, c.G, c.B}
		for j := 0; j < 3; j++ {
			if o := (key+1)*3 + m.RGBIndex[j]%3; o < len(col) {
				col[o] = comp[j]
			}
		}
	}
	return p.write(k, col)
}

// legacyEntry turns an entry into the older keyboards' encoding.
func legacyEntry(e kb.Entry) kb.Entry {
	switch e[0] {
	case kb.KindConsumer:
		return kb.Entry{0x01, 0, e[2], e[3]}
	case kb.KindMouse:
		btn := map[byte]byte{1: 0xF0, 2: 0xF1, 4: 0xF2, 8: 0xF3, 0x10: 0xF4}[e[1]]
		return kb.Entry{0x03, btn, 0, 0}
	case kb.KindMacro:
		return kb.Entry{0x02, e[3], e[1], e[2]}
	case kb.KindFn:
		return kb.Entry{0, 0, 0xB0, 0}
	case kb.KindKey:
		return e
	}
	return kb.Entry{}
}

func (p *rkkb) writeLayer(k *Keyboard, layer int, e [Keys]kb.Entry) error {
	var head byte
	switch layer {
	case 0:
		head = 0x01
	case 1:
		head = 0x10
	default:
		return ErrUnsupported
	}
	buf := make([]byte, 2+4*Keys)
	buf[0], buf[1] = head, 0xF8
	for i, x := range e {
		le := legacyEntry(x)
		copy(buf[2+4*i:], le[:])
	}
	return p.write(k, buf[:0x1F9])
}

func (p *rkkb) writeMacros(k *Keyboard, macros []Macro) error {
	if len(macros) == 0 {
		return nil
	}
	buf := make([]byte, 2+rkMacroSlots*rkMacroSize)
	buf[0] = 0x04
	for i, m := range macros {
		if i >= rkMacroSlots {
			break
		}
		o := 2 + i*rkMacroSize
		for j, ev := range m.Events {
			if 3*(j+1) > rkMacroSize {
				break
			}
			d := min(max(ev.Delay/10, 0), 0x7FF)
			b0 := byte(d & 0x7F)
			if !ev.Down {
				b0 |= 0x80
			}
			b1 := byte(d >> 7 & 0x0F)
			if ev.Mouse {
				b1 |= 0xF0
			}
			buf[o+3*j], buf[o+3*j+1], buf[o+3*j+2] = b0, b1, ev.Usage
		}
	}
	return p.write(k, buf)
}

func (p *rkkb) stream(k *Keyboard, c *Colors) error {
	buf := append([]byte{0x06, 0x00}, planes(c, k.Model.MusicRGBIndex)...)
	return p.write(k, buf)
}

func (p *rkkb) sendURL(*Keyboard, string) error { return ErrUnsupported }

func (p *rkkb) reset(*Keyboard) error { return ErrUnsupported }
