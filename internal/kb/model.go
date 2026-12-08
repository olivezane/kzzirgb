// Package kb reads the KZZI keyboard data: the models, their key layouts and
// options, the light effect key groups and the interface strings.
package kb

import (
	"fmt"
	"image"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"kzzirgb/assets"
)

// Config is the driver's own configuration (cfg.ini).
type Config struct {
	VID       uint16
	PIDs      []uint16
	Names     map[uint16]string
	TouchWeb  string
	UpdateURL string
	ShowMusic bool
	MinDelay  int
	// MacroHasMsKey says which mouse buttons macros may record (bit mask).
	MacroHasMsKey int
}

// Key is a key of a layout.
type Key struct {
	N       int             // its number in the layout, K<N>
	Name    string          // the comment above it, e.g. "Esc"
	Rect    image.Rectangle // on the keyboard picture; empty for keys not drawn
	VK      int             // Windows virtual key; 0 for raw entries
	Default Entry           // what it sends in the default layer
	Index   int             // the key's position in the keyboard's tables
}

// LedOpt says what can be set for a light effect.
type LedOpt struct {
	HW        int  // the value the keyboard knows the effect by; 0 means its position
	Speed     bool // speed can be set
	Light     bool // brightness can be set
	Direct    int  // 1 left and right, 2 up and down
	Random    bool // the colour can be mixed
	ColorNum  bool // a colour can be chosen
	Available bool
}

// Model is a keyboard model (dev/<PID>/kb.ini).
type Model struct {
	PID   uint16
	Name  string
	Fw    int    // 0: RK legacy protocol, 1 and 2: G5KB protocol
	Psd   []byte // signature
	Image string // picture PID

	LayoutKeyNum, KbLayout, LayerNum int
	Keys                             []Key
	// Layer defaults by key number: FN1, FN2 and the Mac layers.
	FN1, FN2, KeyMac, FN1Mac map[int]Entry

	DebounceUI, DebounceHW  []int
	DebounceName            int
	BriNum                  int // packed: brightness steps, speed steps, ...
	RGBIndex                [3]int
	MusicRGBIndex           [3]int
	LedMask                 int
	DefLedIndex             int
	LedOpts                 []LedOpt
	ShowSleepTime           bool
	ShowMusic, ShowRealTime bool
	LightHW, LightUI        []int
	SpeedParam              []int
	DefBri                  int

	GaoshouIndex int
	GameGroups   [][]int // virtual keys of the "game" key groups of custom lighting
	ClrGaoshou   [3]int

	KnobIndex, KnobDef int
	ShowScreen         bool
	ScreenW, ScreenH   int
	MaxScreenFrame     int
	DataUnitSize       int

	PIDWireless, VIDWireless uint16
	ShowAutoDetect           bool

	opt *ini
}

// Opt reads any other option of the model's [OPT] section.
func (m *Model) Opt(key string, def int) int { return m.opt.int("OPT", key, def) }

// KeyByIndex finds the key at position idx of the keyboard's tables.
func (m *Model) KeyByIndex(idx int) *Key {
	for i := range m.Keys {
		if m.Keys[i].Index == idx {
			return &m.Keys[i]
		}
	}
	return nil
}

// KeyByVK finds the key with the virtual key vk.
func (m *Model) KeyByVK(vk int) *Key {
	for i := range m.Keys {
		if m.Keys[i].VK == vk {
			return &m.Keys[i]
		}
	}
	return nil
}

// HasLayer says whether the model has layer l (0 default, 1 FN1, 2 FN2, 3 Tap).
func (m *Model) HasLayer(l int) bool {
	switch l {
	case 0, 1:
		return true
	case 2:
		return len(m.FN2) > 0 || m.LayerNum >= 3
	case 3:
		return m.LayerNum >= 4
	}
	return false
}

// Brightness and speed steps (0..n-1).
func (m *Model) BrightnessSteps() int {
	if n := m.BriNum >> 16 & 0xFF; n > 0 {
		return n + 1
	}
	return 5
}

func (m *Model) SpeedSteps() int {
	if n := m.BriNum >> 8 & 0xFF; n > 0 {
		return n + 1
	}
	return 5
}

var (
	cfgOnce sync.Once
	cfg     *Config
	models  sync.Map
)

// LoadConfig reads cfg.ini.
func LoadConfig() *Config {
	cfgOnce.Do(func() {
		b, _ := fs.ReadFile(assets.FS, "cfg.ini")
		f := parseINI(string(b))
		cfg = &Config{
			VID:           uint16(f.int("OPT", "VID", 0x258A)),
			Names:         map[uint16]string{},
			TouchWeb:      f.str("OPT", "TouchWeb", ""),
			UpdateURL:     f.str("OPT", "UpdateURL", ""),
			ShowMusic:     f.int("OPT", "ShowMusic", 1) != 0,
			MinDelay:      f.int("OPT", "MinDelay", 1),
			MacroHasMsKey: f.int("OPT", "MacroHasMsKey", 7),
		}
		for _, p := range strings.Split(f.str("OPT", "PID", ""), ",") {
			if n, err := strconv.ParseUint(strings.TrimSpace(p), 16, 16); err == nil {
				cfg.PIDs = append(cfg.PIDs, uint16(n))
			}
		}
		for _, l := range f.sections["OPT"] {
			if strings.HasPrefix(strings.ToLower(l.Key), "devname") {
				p, name, ok := strings.Cut(l.Value, ",")
				if n, err := strconv.ParseUint(strings.TrimSpace(p), 16, 16); ok && err == nil {
					cfg.Names[uint16(n)] = strings.TrimSpace(name)
				}
			}
		}
	})
	return cfg
}

// Supported says whether pid is a known model.
func (c *Config) Supported(pid uint16) bool {
	for _, p := range c.PIDs {
		if p == pid {
			return true
		}
	}
	return false
}

var reKey = regexp.MustCompile(`^[Kk](\d+)$`)

// LoadModel reads the model with the product ID pid.
func LoadModel(pid uint16) (*Model, error) {
	if m, ok := models.Load(pid); ok {
		return m.(*Model), nil
	}
	dir := fmt.Sprintf("dev/%04X", pid)
	b, err := fs.ReadFile(assets.FS, dir+"/kb.ini")
	if err != nil {
		return nil, fmt.Errorf("no layout for %04X", pid)
	}
	f := parseINI(string(b))
	m := &Model{PID: pid, Name: LoadConfig().Names[pid], opt: f}
	if m.Name == "" {
		m.Name = fmt.Sprintf("KZZI %04X", pid)
	}
	m.Fw = f.int("OPT", "Fw", 0)
	for _, v := range parseInts(f.str("OPT", "Psd", ""), true) {
		m.Psd = append(m.Psd, byte(v))
	}
	m.Image = fmt.Sprintf("%04X", pid)
	if v := f.int("OPT", "KbImgUse", 0); v != 0 {
		m.Image = fmt.Sprintf("%04X", v)
	}
	m.LayoutKeyNum = f.int("OPT", "LayoutKeyNum", 0)
	m.KbLayout = f.int("OPT", "KbLayout", 0)
	m.LayerNum = f.int("OPT", "LayerNum", 0)
	m.DebounceUI = f.ints("OPT", "DebounceUI")
	m.DebounceHW = f.ints("OPT", "DebounceHW")
	m.DebounceName = f.int("OPT", "DebounceName", 0)
	m.BriNum = f.int("OPT", "BriNum", 0x040404)
	m.RGBIndex = triple(f.ints("OPT", "RGBIndex"), [3]int{0, 1, 2})
	m.MusicRGBIndex = triple(f.ints("OPT", "MusicRGBIndex"), m.RGBIndex)
	m.LedMask = f.int("OPT", "LedMask", 0)
	m.DefLedIndex = f.int("OPT", "DefLedIndex", 0)
	m.ShowSleepTime = f.int("OPT", "ShowSleepTime", 0) != 0
	m.ShowMusic = f.int("OPT", "ShowMusic", 1) != 0
	m.ShowRealTime = f.int("OPT", "ShowRealTime", 1) != 0
	m.LightHW = f.ints("OPT", "LightHW")
	m.LightUI = f.ints("OPT", "LightUI")
	m.SpeedParam = f.ints("OPT", "SpeedParam")
	m.DefBri = f.int("OPT", "DefBri", -1)
	m.GaoshouIndex = f.int("OPT", "GaoshouIndex", -1)
	m.ClrGaoshou = triple(f.ints("OPT", "clrGaoshou"), [3]int{255, 255, 255})
	for i := 1; ; i++ {
		v, ok := f.get("OPT", fmt.Sprintf("GaoshouKey%d", i))
		if !ok {
			break
		}
		m.GameGroups = append(m.GameGroups, parseInts(v, true))
	}
	m.KnobIndex = f.int("OPT", "KnobIndex", -1)
	m.KnobDef = f.int("OPT", "KnobDef", 0)
	m.ShowScreen = f.int("OPT", "ShowScreen", 0) != 0
	if s := f.ints("OPT", "siScreen"); len(s) == 2 {
		m.ScreenW, m.ScreenH = s[0], s[1]
	}
	m.MaxScreenFrame = f.int("OPT", "MaxScreenFrame", 0)
	m.DataUnitSize = f.int("OPT", "DataUnitSize", 512)
	m.PIDWireless = uint16(f.int("OPT", "PID_Wireless", 0))
	m.VIDWireless = uint16(f.int("OPT", "VID_Wireless", 0))
	m.ShowAutoDetect = f.int("OPT", "ShowAutoDetect", 0) != 0

	n := 21
	if m.Fw != 0 {
		n = 19
	}
	for i := 1; i <= n; i++ {
		o := LedOpt{}
		if v, ok := f.get("OPT", fmt.Sprintf("LedOpt%d", i)); ok {
			p := parseInts(v, false)
			for len(p) < 6 {
				p = append(p, 0)
			}
			o = LedOpt{HW: p[0], Speed: p[1] != 0, Light: p[2] != 0, Direct: p[3], Random: p[4] != 0, ColorNum: p[5] != 0, Available: true}
		} else if m.Fw != 0 {
			// The G5KB layouts leave out the effects without settings.
			o = LedOpt{Available: true}
		}
		if m.LedMask&(1<<(i-1)) != 0 {
			o.Available = false
		}
		m.LedOpts = append(m.LedOpts, o)
	}

	for _, l := range f.sections["KEY"] {
		mm := reKey.FindStringSubmatch(l.Key)
		if mm == nil {
			continue
		}
		num, _ := strconv.Atoi(mm[1])
		p := splitFields(l.Value)
		if len(p) < 8 {
			continue
		}
		x1, y1, x2, y2 := atoi(p[0]), atoi(p[1]), atoi(p[2]), atoi(p[3])
		k := Key{N: num, Name: l.Comment, Rect: image.Rect(x1, y1, x2, y2), Index: atoi(p[7])}
		k.VK, k.Default = parseEntry(p[4:7])
		m.Keys = append(m.Keys, k)
	}
	sort.SliceStable(m.Keys, func(a, b int) bool { return m.Keys[a].N < m.Keys[b].N })
	m.FN1 = layerSection(f, "FN1")
	m.FN2 = layerSection(f, "FN2")
	m.KeyMac = layerSection(f, "KEY_MAC")
	m.FN1Mac = layerSection(f, "FN1_MAC")
	models.Store(pid, m)
	return m, nil
}

func triple(v []int, def [3]int) [3]int {
	if len(v) < 3 {
		return def
	}
	return [3]int{v[0], v[1], v[2]}
}

func splitFields(s string) []string {
	p := strings.Split(s, ",")
	for i := range p {
		p[i] = strings.TrimSpace(p[i])
	}
	return p
}

func atoi(s string) int {
	n, _ := parseNum(s)
	return int(n)
}

// parseEntry reads "type,a,b" of a layout line: 0x02,VK,mod or 0x09,0x01,raw.
func parseEntry(p []string) (vk int, e Entry) {
	switch atoi(p[0]) {
	case 0x02:
		vk = atoi(p[1])
		return vk, VKEntry(vk, atoi(p[2]))
	case 0x09:
		return 0, EntryOf(uint32(atoi(p[2])))
	case 0x0B:
		return 0, Entry{0x0B, 0, 0, byte(atoi(p[2]))}
	}
	return 0, Entry{}
}

func layerSection(f *ini, sec string) map[int]Entry {
	out := map[int]Entry{}
	for _, l := range f.sections[sec] {
		mm := reKey.FindStringSubmatch(l.Key)
		if mm == nil {
			continue
		}
		num, _ := strconv.Atoi(mm[1])
		p := splitFields(l.Value)
		if len(p) >= 8 { // a full key line
			p = p[4:7]
		}
		if len(p) < 3 {
			continue
		}
		_, e := parseEntry(p)
		out[num] = e
	}
	return out
}

// Picture returns the keyboard picture of the model: "keyimg.png" for the
// keys, "kbled.png" for the lighting.
func (m *Model) Picture(name string) []byte {
	b, _ := fs.ReadFile(assets.FS, "img/map.txt")
	for _, l := range strings.Split(string(b), "\n") {
		p := strings.Fields(l)
		if len(p) == 3 && p[0] == m.Image && p[1] == name {
			data, _ := fs.ReadFile(assets.FS, path.Join("img", p[2]))
			return data
		}
	}
	return nil
}

// Effect is a key group animation of the light effect files: frames of key
// groups, each group a list of keys.
type Effect [][][]int // [step][group] -> key indexes

// LoadEffect reads a light effect file ("audiobar", "flower", "happy",
// "stream_h", "wheel_unit") for the model: the model's own, or the one for its
// layout.
func (m *Model) LoadEffect(name string) Effect {
	for _, p := range []string{
		fmt.Sprintf("dev/%04X/et/%s.txt", m.PID, name),
		fmt.Sprintf("dev/%04X/cartoon/%s.txt", m.PID, name),
		fmt.Sprintf("et/%d/%s.txt", m.KbLayout, name),
		fmt.Sprintf("et/5/%s.txt", name),
	} {
		b, err := fs.ReadFile(assets.FS, p)
		if err != nil {
			continue
		}
		var out Effect
		for _, l := range strings.Split(string(b), "\n") {
			l = strings.TrimSpace(l)
			if l == "" || strings.HasPrefix(l, ";") {
				continue
			}
			var step [][]int
			for _, g := range strings.Split(l, ":") {
				var keys []int
				for _, n := range strings.Split(g, ",") {
					if k := m.keyByETName(strings.ToLower(strings.TrimSpace(n))); k != nil {
						keys = append(keys, k.Index)
					}
				}
				step = append(step, keys)
			}
			out = append(out, step)
		}
		return out
	}
	return nil
}

func (m *Model) keyByETName(n string) *Key {
	if n == "" {
		return nil
	}
	if len(n) > 1 && n[0] == 'k' {
		if num, err := strconv.Atoi(n[1:]); err == nil {
			for i := range m.Keys {
				if m.Keys[i].N == num {
					return &m.Keys[i]
				}
			}
			return nil
		}
	}
	vk, ok := etNames[n]
	if !ok {
		return nil
	}
	if k := m.KeyByVK(vk); k != nil {
		return k
	}
	// Generic modifiers name either side.
	switch vk {
	case 0xA2:
		return m.KeyByVK(0x11)
	case 0xA0:
		return m.KeyByVK(0x10)
	case 0xA4:
		return m.KeyByVK(0x12)
	}
	return nil
}

// GameGroupKeys turns a game group's virtual keys into key indexes.
func (m *Model) GameGroupKeys(g int) []int {
	if g < 0 || g >= len(m.GameGroups) {
		return nil
	}
	var out []int
	for _, vk := range m.GameGroups[g] {
		if k := m.KeyByVK(vk); k != nil {
			out = append(out, k.Index)
		}
	}
	return out
}
