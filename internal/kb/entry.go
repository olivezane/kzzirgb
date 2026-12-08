package kb

import (
	"fmt"
	"strings"
)

// Entry is what a key sends, as the keyboard stores it: 4 bytes whose first
// names the kind.
//
//	00 mod k1 k2   keys with modifiers (a combination holds up to two keys)
//	01 btn 01 00   mouse buttons (bit mask)
//	02 00 hi lo    consumer control (media) usage
//	03 mode n idx  macro idx: mode 1 repeats n times, 2 loops until any key, 4 while held
//	07 00 00 fn    system functions (wireless channels, layouts, Win lock)
//	08 a b c       lighting functions
//	0D 00 00 00    Fn
type Entry [4]byte

// Kinds of entries.
const (
	KindKey      = 0x00
	KindMouse    = 0x01
	KindConsumer = 0x02
	KindMacro    = 0x03
	KindSystem   = 0x07
	KindLight    = 0x08
	KindFn       = 0x0D
	KindFn2      = 0x0E
)

// Macro play modes.
const (
	MacroRepeat    = 1
	MacroUntilKey  = 2
	MacroWhileHeld = 4
)

func (e Entry) Uint32() uint32 {
	return uint32(e[0])<<24 | uint32(e[1])<<16 | uint32(e[2])<<8 | uint32(e[3])
}

// EntryOf makes an entry from its value as the layouts write it, 0xAABBCCDD.
func EntryOf(v uint32) Entry { return Entry{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)} }

func (e Entry) IsZero() bool { return e == Entry{} }

// KeyEntry makes a keyboard entry.
func KeyEntry(mod, usage byte) Entry { return Entry{KindKey, mod, 0, usage} }

// ConsumerEntry makes a media entry.
func ConsumerEntry(u uint16) Entry { return Entry{KindConsumer, 0, byte(u >> 8), byte(u)} }

// MacroEntry makes an entry that plays macro idx.
func MacroEntry(idx, mode, n int) Entry { return Entry{KindMacro, byte(mode), byte(n), byte(idx)} }

// Func is a function a key can be given, with the text ID of its name.
type Func struct {
	Entry Entry
	Text  string // tc_ ID in the original string tables, or our own
}

// Group is a family of functions.
type Group struct {
	Text  string
	Funcs []Func
}

// MediaFuncs are the multimedia functions.
var MediaFuncs = []Func{
	{ConsumerEntry(0xCD), "tc_PL"}, {ConsumerEntry(0xB7), "tc_stop"}, {ConsumerEntry(0xB6), "tc_pre_media"},
	{ConsumerEntry(0xB5), "tc_next_media"}, {ConsumerEntry(0xE9), "tc_vol_up"}, {ConsumerEntry(0xEA), "tc_vol_dw"},
	{ConsumerEntry(0xE2), "tc_mute"}, {ConsumerEntry(0x6F), "tc_briup"}, {ConsumerEntry(0x70), "tc_bridn"},
	{ConsumerEntry(0x183), "tc_kbmedia_msel"}, {ConsumerEntry(0x18A), "tc_kbmedia_mail"},
	{ConsumerEntry(0x192), "tc_kbmedia_cal"}, {ConsumerEntry(0x194), "tc_kbmedia_explore"},
	{ConsumerEntry(0x221), "tc_kbmedia_search"}, {ConsumerEntry(0x223), "tc_kbmedia_main"},
	{ConsumerEntry(0x226), "tc_kbmedia_stop"}, {ConsumerEntry(0x227), "tc_kbmedia_refresh"},
	{ConsumerEntry(0x22A), "tc_kbmedia_favor"},
}

// MouseFuncs are the mouse functions.
var MouseFuncs = []Func{
	{Entry{KindMouse, 0x01, 0x01, 0}, "tc_click"}, {Entry{KindMouse, 0x02, 0x01, 0}, "tc_menu"},
	{Entry{KindMouse, 0x04, 0x01, 0}, "tc_middle"}, {Entry{KindMouse, 0x10, 0x01, 0}, "tc_forward"},
	{Entry{KindMouse, 0x08, 0x01, 0}, "tc_back"}, {Entry{KindMouse, 0, 0, 0x01}, "tc_scrollup"},
	{Entry{KindMouse, 0, 0, 0xFF}, "tc_scrolldown"},
}

// OfficeFuncs are the Windows shortcuts; the keyboard keeps the key of a
// shortcut in its third byte.
var OfficeFuncs = []Func{
	{Entry{KindKey, ModLCtrl, 0x1B, 0}, "tc_office1"}, {Entry{KindKey, ModLCtrl, 0x19, 0}, "tc_office2"},
	{Entry{KindKey, ModLCtrl, 0x16, 0}, "tc_office3"}, {Entry{KindKey, ModLWin, 0x07, 0}, "tc_office4"},
	{Entry{KindKey, ModLWin, 0x0F, 0}, "tc_office5"}, {Entry{KindKey, ModLAlt, 0x2B, 0}, "tc_office6"},
	{Entry{KindKey, ModLAlt, 0x3D, 0}, "tc_office7"},
}

// LightFuncs are the lighting functions of the keyboards with Fw set, in the
// order of tc_kbin1-21.
var LightFuncs = []Func{
	{EntryOf(0x08000000), "tc_kbin1"}, {EntryOf(0x08000100), "tc_kbin2"}, {EntryOf(0x08000200), "tc_kbin3"},
	{EntryOf(0x08092000), "tc_kbin4"}, {EntryOf(0x08092100), "tc_kbin5"}, {EntryOf(0x08092200), "tc_kbin6"},
	{EntryOf(0x08020100), "tc_kbin7"}, {EntryOf(0x08020200), "tc_kbin8"}, {EntryOf(0x08020000), "tc_kbin9"},
	{EntryOf(0x08030100), "tc_kbin10"}, {EntryOf(0x08030200), "tc_kbin11"}, {EntryOf(0x08030000), "tc_kbin12"},
	{EntryOf(0x08040100), "tc_kbin13"}, {EntryOf(0x08040200), "tc_kbin14"}, {EntryOf(0x08040000), "tc_kbin15"},
	{EntryOf(0x07000000), "tc_kbin16"}, {EntryOf(0x07000001), "tc_kbin17"}, {EntryOf(0x07000004), "tc_kbin18"},
	{EntryOf(0x07000020), "tc_kbin19"}, {EntryOf(0x07000021), "tc_kbin20"}, {EntryOf(0x08070000), "tc_kbin21"},
}

// systemNames names the system functions the string tables do not.
var systemNames = map[uint32]string{
	0x07000005: "BT1", 0x07000006: "BT2", 0x07000007: "BT3", 0x07000008: "2.4G", 0x07000009: "USB",
	0x0700000A: "EMI Test", 0x07000022: "SP_O_Mode", 0x07000023: "SP_L_Mode", 0x08FF0000: "LED On/Off",
}

// SystemFuncs are the wireless functions.
var SystemFuncs = []Func{
	{EntryOf(0x07000005), "BT1"}, {EntryOf(0x07000006), "BT2"}, {EntryOf(0x07000007), "BT3"},
	{EntryOf(0x07000008), "2.4G"}, {EntryOf(0x07000009), "USB"},
}

// Describe names the entry; text gives the strings of the tc_ IDs.
func (e Entry) Describe(text func(string) string) string {
	for _, list := range [][]Func{MediaFuncs, MouseFuncs, OfficeFuncs, LightFuncs} {
		for _, f := range list {
			if f.Entry == e {
				return text(f.Text)
			}
		}
	}
	if n, ok := systemNames[e.Uint32()]; ok {
		return n
	}
	switch e[0] {
	case KindKey:
		var parts []string
		for _, m := range ModNames {
			if e[1]&m.Bit != 0 {
				parts = append(parts, m.Name)
			}
		}
		if e[2] != 0 {
			parts = append(parts, UsageName(e[2]))
		}
		if e[3] != 0 {
			parts = append(parts, UsageName(e[3]))
		}
		if len(parts) == 0 {
			return text("tc_key_off")
		}
		return strings.Join(parts, " + ")
	case KindMouse:
		return text("tc_msfun")
	case KindConsumer:
		return fmt.Sprintf("Media 0x%03X", int(e[2])<<8|int(e[3]))
	case KindMacro:
		return fmt.Sprintf("%s %d", text("tc_mac_def"), int(e[3])+1)
	case KindFn:
		return "Fn"
	case KindFn2:
		return "Fn2"
	}
	return fmt.Sprintf("0x%08X", e.Uint32())
}
