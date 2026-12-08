package kb

import "strings"

// Modifier bits of a keyboard entry, as the HID boot report orders them.
const (
	ModLCtrl  = 0x01
	ModLShift = 0x02
	ModLAlt   = 0x04
	ModLWin   = 0x08
	ModRCtrl  = 0x10
	ModRShift = 0x20
	ModRAlt   = 0x40
	ModRWin   = 0x80
)

// Special virtual keys of the layouts.
const (
	VKFn       = 0xFA
	VKFn2      = 0xFB
	VKNumEnter = 0xFD
)

// vkModifier maps the modifier virtual keys to their bit.
var vkModifier = map[int]byte{
	0xA2: ModLCtrl, 0x11: ModLCtrl, 0xA0: ModLShift, 0x10: ModLShift, 0xA4: ModLAlt, 0x12: ModLAlt, 0x5B: ModLWin,
	0xA3: ModRCtrl, 0xA1: ModRShift, 0xA5: ModRAlt, 0x5C: ModRWin,
}

// vkUsage maps Windows virtual keys to HID keyboard usages.
var vkUsage = map[int]byte{
	0x0D: 0x28, 0x1B: 0x29, 0x08: 0x2A, 0x09: 0x2B, 0x20: 0x2C, 0xBD: 0x2D, 0xBB: 0x2E, 0xDB: 0x2F,
	0xDD: 0x30, 0xDC: 0x31, 0xBA: 0x33, 0xDE: 0x34, 0xC0: 0x35, 0xBC: 0x36, 0xBE: 0x37, 0xBF: 0x38,
	0x14: 0x39, 0x2C: 0x46, 0x91: 0x47, 0x13: 0x48, 0x2D: 0x49, 0x24: 0x4A, 0x21: 0x4B, 0x2E: 0x4C,
	0x23: 0x4D, 0x22: 0x4E, 0x27: 0x4F, 0x25: 0x50, 0x28: 0x51, 0x26: 0x52, 0x90: 0x53, 0x6F: 0x54,
	0x6A: 0x55, 0x6D: 0x56, 0x6B: 0x57, VKNumEnter: 0x58, 0x60: 0x62, 0x6E: 0x63, 0xE2: 0x64, 0x5D: 0x65,
}

func init() {
	for vk := 0x41; vk <= 0x5A; vk++ {
		vkUsage[vk] = byte(0x04 + vk - 0x41)
	}
	for vk := 0x31; vk <= 0x39; vk++ {
		vkUsage[vk] = byte(0x1E + vk - 0x31)
	}
	vkUsage[0x30] = 0x27
	for vk := 0x70; vk <= 0x7B; vk++ { // F1-F12
		vkUsage[vk] = byte(0x3A + vk - 0x70)
	}
	for vk := 0x7C; vk <= 0x87; vk++ { // F13-F24
		vkUsage[vk] = byte(0x68 + vk - 0x7C)
	}
	for vk := 0x61; vk <= 0x69; vk++ { // keypad 1-9
		vkUsage[vk] = byte(0x59 + vk - 0x61)
	}
}

// VKEntry is the device entry a layout's virtual key sends by default.
func VKEntry(vk int, mod int) Entry {
	if vk == VKFn {
		return Entry{0x0D, 0, 0, 0}
	}
	if vk == VKFn2 {
		return Entry{0x0E, 0, 0, 0}
	}
	if m, ok := vkModifier[vk]; ok {
		return Entry{0, m | byte(mod), 0, 0}
	}
	return Entry{0, byte(mod), 0, vkUsage[vk]}
}

// usageNames names the HID keyboard usages.
var usageNames = map[byte]string{
	0x28: "Enter", 0x29: "Esc", 0x2A: "Backspace", 0x2B: "Tab", 0x2C: "Space", 0x2D: "-", 0x2E: "=",
	0x2F: "[", 0x30: "]", 0x31: "\\", 0x32: "#", 0x33: ";", 0x34: "'", 0x35: "`", 0x36: ",", 0x37: ".", 0x38: "/",
	0x39: "CapsLock", 0x46: "PrtSc", 0x47: "ScrLk", 0x48: "Pause", 0x49: "Insert", 0x4A: "Home", 0x4B: "PgUp",
	0x4C: "Delete", 0x4D: "End", 0x4E: "PgDn", 0x4F: "→", 0x50: "←", 0x51: "↓", 0x52: "↑", 0x53: "NumLock",
	0x54: "Num /", 0x55: "Num *", 0x56: "Num -", 0x57: "Num +", 0x58: "Num Enter", 0x62: "Num 0", 0x63: "Num .",
	0x64: "ISO \\", 0x65: "Menu",
}

var usageByName = map[string]byte{}

func init() {
	for i := byte(0); i < 26; i++ {
		usageNames[0x04+i] = string(rune('A' + i))
	}
	for i := byte(0); i < 9; i++ {
		usageNames[0x1E+i] = string(rune('1' + i))
		usageNames[0x59+i] = "Num " + string(rune('1'+i))
	}
	usageNames[0x27] = "0"
	for i := byte(0); i < 12; i++ {
		usageNames[0x3A+i] = "F" + itoa(int(i)+1)
		usageNames[0x68+i] = "F" + itoa(int(i)+13)
	}
	for u, n := range usageNames {
		usageByName[strings.ToLower(n)] = u
	}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

// UsageName names a HID keyboard usage.
func UsageName(u byte) string {
	if n, ok := usageNames[u]; ok {
		return n
	}
	return "0x" + hex2(u)
}

// Usages lists the keyboard usages a key can be given, in keyboard order.
func Usages() []byte {
	var out []byte
	for u := byte(0x04); u <= 0x73; u++ {
		if _, ok := usageNames[u]; ok {
			out = append(out, u)
		}
	}
	return out
}

func hex2(b byte) string {
	const h = "0123456789ABCDEF"
	return string([]byte{h[b>>4], h[b&15]})
}

// ModNames names the modifier bits, left ones first.
var ModNames = []struct {
	Bit  byte
	Name string
}{
	{ModLCtrl, "Ctrl"}, {ModLShift, "Shift"}, {ModLAlt, "Alt"}, {ModLWin, "Win"},
	{ModRCtrl, "RCtrl"}, {ModRShift, "RShift"}, {ModRAlt, "RAlt"}, {ModRWin, "RWin"},
}

// etNames maps the key names of the light effect files to virtual keys.
var etNames = map[string]int{
	"esc": 0x1B, "~": 0xC0, "tab": 0x09, "caps": 0x14, "shift": 0xA0, "ctrl": 0xA2, "win": 0x5B, "alt": 0xA4,
	"space": 0x20, "ralt": 0xA5, "fn": VKFn, "rctrl": 0xA3, "rshift": 0xA1, "app": 0x5D, "enter": 0x0D,
	"back": 0x08, "|": 0xDC, "-": 0xBD, "=": 0xBB, "[": 0xDB, "]": 0xDD, ";": 0xBA, "'": 0xDE, "<": 0xBC,
	">": 0xBE, "?": 0xBF, "left": 0x25, "up": 0x26, "right": 0x27, "down": 0x28, "ins": 0x2D, "del": 0x2E,
	"home": 0x24, "end": 0x23, "pgup": 0x21, "pgdn": 0x22, "print": 0x2C, "scroll": 0x91, "pause": 0x13,
	"numlock": 0x90, "num/": 0x6F, "num*": 0x6A, "num-": 0x6D, "num+": 0x6B, "numenter": VKNumEnter, "num.": 0x6E,
}

func init() {
	for c := 'a'; c <= 'z'; c++ {
		etNames[string(c)] = int(c - 'a' + 'A')
	}
	for c := '0'; c <= '9'; c++ {
		etNames[string(c)] = int(c)
		etNames["num"+string(c)] = int(c-'0') + 0x60
	}
	for i := 1; i <= 24; i++ {
		etNames["f"+itoa(i)] = 0x6F + i
	}
}
