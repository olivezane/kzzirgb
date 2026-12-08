package kb

import (
	"strconv"
	"strings"
)

// iniLine is a key of an INI section, with the comment above it.
type iniLine struct {
	Key, Value, Comment string
}

type ini struct {
	sections map[string][]iniLine
}

func parseINI(s string) *ini {
	f := &ini{sections: map[string][]iniLine{}}
	sec, comment := "", ""
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case l == "":
		case strings.HasPrefix(l, ";"):
			comment = strings.TrimSpace(l[1:])
		case strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]"):
			sec = strings.ToUpper(l[1 : len(l)-1])
			comment = ""
		default:
			k, v, ok := strings.Cut(l, "=")
			if !ok {
				continue
			}
			if i := strings.Index(v, ";"); i >= 0 {
				v = v[:i]
			}
			f.sections[sec] = append(f.sections[sec], iniLine{strings.TrimSpace(k), strings.TrimSpace(v), comment})
			comment = ""
		}
	}
	return f
}

func (f *ini) get(sec, key string) (string, bool) {
	for _, l := range f.sections[sec] {
		if strings.EqualFold(l.Key, key) {
			return l.Value, true
		}
	}
	return "", false
}

func (f *ini) str(sec, key, def string) string {
	if v, ok := f.get(sec, key); ok {
		return v
	}
	return def
}

func (f *ini) int(sec, key string, def int) int {
	v, ok := f.get(sec, key)
	if !ok {
		return def
	}
	n, err := parseNum(v)
	if err != nil {
		return def
	}
	return int(n)
}

func (f *ini) ints(sec, key string) []int {
	v, ok := f.get(sec, key)
	if !ok {
		return nil
	}
	return parseInts(v, false)
}

// parseNum reads decimal or 0x-prefixed hexadecimal numbers.
func parseNum(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if len(s) > 2 && (s[:2] == "0x" || s[:2] == "0X") {
		n, err := strconv.ParseUint(s[2:], 16, 64)
		return int64(n), err
	}
	return strconv.ParseInt(s, 10, 64)
}

// parseInts reads a comma separated list; hex reads plain numbers as hexadecimal.
func parseInts(s string, hex bool) []int {
	var out []int
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		var n int64
		var err error
		if hex && !strings.HasPrefix(strings.ToLower(p), "0x") {
			var u uint64
			u, err = strconv.ParseUint(p, 16, 64)
			n = int64(u)
		} else {
			n, err = parseNum(p)
		}
		if err != nil {
			continue
		}
		out = append(out, int(n))
	}
	return out
}
