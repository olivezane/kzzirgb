package device

import (
	"fmt"
	"image/color"
	"unicode/utf16"

	"kzzirgb/internal/kb"
)

// g5kb is the protocol of the keyboards with Fw set: 520-byte feature
// reports, [ID][cmd][arg][0][chunks][chunk][len lo][len hi] and up to 512 bytes.
type g5kb struct {
	rid byte
}

const (
	cmdLayer    = 0x03
	cmdConfig   = 0x04
	cmdMacro    = 0x05
	cmdCustom   = 0x06
	cmdStream   = 0x08
	cmdPalette  = 0x0A
	cmdReset    = 0x11
	cmdURL      = 0x12
	configLen   = 0x80
	paletteLen  = 20 * 7 * 3
	chunkData   = 512
	reportLen   = 520
	effectOff   = 18 // the "off" effect, last of the 19
	effectOwn   = 17 // the custom effect
	cfgDebounce = 3
	cfgCustom   = 9
	cfgMode     = 10
	cfgTap      = 22
	cfgSleep    = 24
	cfgKnob     = 36 // what the knob does
	cfgManualOS = 47 // 1 turns the detection of the system off
	cfgModes    = 58
)

// DefaultPalette is the colour list of every effect.
var DefaultPalette = [7]color.RGBA{
	{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 0, 255},
	{255, 0, 255, 255}, {0, 255, 255, 255}, {255, 255, 255, 255},
}

func (p *g5kb) send(k *Keyboard, cmd, arg byte, data []byte, gap int) error {
	chunks := (len(data) + chunkData - 1) / chunkData
	if chunks == 0 {
		chunks = 1
	}
	for i := 0; i < chunks; i++ {
		part := data[min(i*chunkData, len(data)):min((i+1)*chunkData, len(data))]
		buf := make([]byte, reportLen)
		buf[0], buf[1], buf[2], buf[4], buf[5] = p.rid, cmd, arg, byte(chunks), byte(i)
		buf[6], buf[7] = byte(len(part)), byte(len(part)>>8)
		copy(buf[8:], part)
		var err error
		for try := 0; try < 3; try++ {
			if err = k.dev.SetFeature(buf); err == nil {
				break
			}
			sleep(50)
		}
		if err != nil {
			return fmt.Errorf("cmd %02x: %w", cmd, err)
		}
		if chunks > 1 {
			sleep(gap)
		}
	}
	return nil
}

func (p *g5kb) read(k *Keyboard, cmd, arg byte, n int) ([]byte, error) {
	var last error
	for try := 0; try < 3; try++ {
		buf := make([]byte, reportLen)
		buf[0], buf[1], buf[2], buf[4], buf[6], buf[7] = p.rid, cmd|0x80, arg, 1, byte(n), byte(n>>8)
		if err := k.dev.SetFeature(buf); err != nil {
			last = err
			sleep(50)
			continue
		}
		sleep(25)
		in := make([]byte, reportLen)
		in[0] = p.rid
		if _, err := k.dev.GetFeature(in); err != nil {
			last = err
			sleep(50)
			continue
		}
		if in[1] != cmd|0x80 {
			last = fmt.Errorf("read %02x: got %02x", cmd, in[1])
			sleep(50)
			continue
		}
		return in[8 : 8+n], nil
	}
	return nil, last
}

func (p *g5kb) readConfig(k *Keyboard) ([]byte, error) { return p.read(k, cmdConfig, 0, configLen) }

func (p *g5kb) modify(k *Keyboard, f func(c []byte)) error {
	c, err := p.readConfig(k)
	if err != nil {
		return err
	}
	c = append([]byte(nil), c...)
	f(c)
	return p.send(k, cmdConfig, 0, c, 0)
}

func (p *g5kb) writeSettings(k *Keyboard, s Settings) error {
	return p.modify(k, func(c []byte) {
		if s.Debounce > 0 {
			c[cfgDebounce] = byte(s.Debounce)
		}
		c[cfgSleep] = byte(s.Sleep)
		c[cfgTap] = 0
		if s.TapLayer {
			c[cfgTap] = byte(min(max(s.TapTime, 1), 127))
		}
		if s.Knob >= 0 && s.Knob < 4 {
			c[cfgKnob] = byte(s.Knob)
		}
		switch s.AutoOS {
		case 1:
			c[cfgManualOS] = 0
		case 2:
			c[cfgManualOS] = 1
		}
	})
}

// HWEffect is the value the keyboard knows effect i (0-based) by.
func HWEffect(m *kb.Model, i int) int {
	if m.Fw != 0 && i == effectOff {
		return 0
	}
	if i >= 0 && i < len(m.LedOpts) && m.LedOpts[i].HW != 0 {
		return m.LedOpts[i].HW
	}
	return i + 1
}

// IsCustomEffect says whether effect i shows the keys' own colours.
func IsCustomEffect(m *kb.Model, i int) bool {
	if m.Fw != 0 {
		return i == effectOwn
	}
	return i == 13 // tc_led_mode14
}

func (p *g5kb) writeLighting(k *Keyboard, l Lighting) error {
	m := k.Model
	pal := make([]byte, paletteLen)
	for mode := 0; mode < 20; mode++ {
		for s, c := range DefaultPalette {
			if mode > 0 && s == 0 && mode-1 < len(l.Modes) {
				c = l.Modes[mode-1].Color
			}
			comp := [3]byte{c.R, c.G, c.B}
			for j := 0; j < 3; j++ {
				pal[(mode*7+s)*3+j] = comp[m.RGBIndex[j]%3]
			}
		}
	}
	if err := p.send(k, cmdPalette, 0, pal, 0); err != nil {
		return err
	}
	custom := IsCustomEffect(m, l.Effect)
	if custom {
		if err := p.send(k, cmdCustom, 0, planes(&l.Custom, m.RGBIndex), 0); err != nil {
			return err
		}
	}
	return p.modify(k, func(c []byte) {
		c[cfgMode] = byte(HWEffect(m, l.Effect))
		c[cfgCustom] = 0
		if custom {
			c[cfgCustom] = 1
		}
		for i, s := range l.Modes {
			hw := HWEffect(m, i)
			if hw < 1 || hw > 20 {
				continue
			}
			o := cfgModes + 2*(hw-1)
			idx := byte(0)
			if s.Mix {
				idx = 7
			}
			c[o] = byte(s.Brightness)
			c[o+1] = byte(s.Speed)<<4 | idx
		}
	})
}

func (p *g5kb) writeLayer(k *Keyboard, layer int, e [Keys]kb.Entry) error {
	data := make([]byte, 4*Keys)
	for i, x := range e {
		copy(data[4*i:], x[:])
	}
	return p.send(k, cmdLayer, byte(layer), data, 0)
}

// encodeMacros lays out the macros one after the other:
// [events u16][size of the rest u16][name bytes u8][name UTF-16LE][events],
// each event [0x00 down | 0x80 up][delay hi][delay lo][usage].
func encodeMacros(macros []Macro) []byte {
	var out []byte
	for _, m := range macros {
		name := utf16.Encode([]rune(m.Name))
		if len(name) > 32 {
			name = name[:32]
		}
		body := []byte{byte(2 * len(name))}
		for _, c := range name {
			body = append(body, byte(c), byte(c>>8))
		}
		for _, ev := range m.Events {
			b0 := byte(0x80)
			if ev.Down {
				b0 = 0
			}
			if ev.Mouse {
				b0 |= 0x40
			}
			d := min(max(ev.Delay, 0), 0xFFFF)
			body = append(body, b0, byte(d>>8), byte(d), ev.Usage)
		}
		n := len(m.Events)
		out = append(out, byte(n), byte(n>>8), byte(len(body)), byte(len(body)>>8))
		out = append(out, body...)
	}
	return out
}

func (p *g5kb) writeMacros(k *Keyboard, macros []Macro) error {
	if len(macros) == 0 {
		return nil
	}
	return p.send(k, cmdMacro, 0, encodeMacros(macros), 200)
}

func (p *g5kb) stream(k *Keyboard, c *Colors) error {
	return p.send(k, cmdStream, 0, planes(c, k.Model.MusicRGBIndex), 0)
}

func (p *g5kb) sendURL(k *Keyboard, url string) error {
	b := append([]byte(url), 0)
	return p.send(k, cmdURL, 0, b, 0)
}

func (p *g5kb) reset(k *Keyboard) error { return p.send(k, cmdReset, 0, []byte{0}, 0) }
