// Package update reads the vendor's list of driver and firmware updates,
// update_version.xml next to the driver's UpdateURL.
package update

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// Firmware is a firmware update of a keyboard model.
type Firmware struct {
	Version string
	URL     string
}

// Info is what the vendor publishes.
type Info struct {
	Driver    string // version of the official driver
	DriverURL string
	Firmware  map[uint16]Firmware // by PID
}

// Check downloads and reads the list.
func Check(ctx context.Context, base string) (*Info, error) {
	if base == "" {
		return nil, fmt.Errorf("no update address")
	}
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", base+"update_version.xml", nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("update list: %s", res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// Parse reads the list, in UTF-8 or UTF-16.
func Parse(b []byte) (*Info, error) {
	b = toUTF8(b)
	// The encoding the declaration names is the one decoded above.
	if i := bytes.Index(b, []byte("?>")); bytes.HasPrefix(bytes.TrimSpace(b), []byte("<?xml")) && i > 0 {
		b = b[i+2:]
	}
	info := &Info{Firmware: map[uint16]Firmware{}}
	d := xml.NewDecoder(bytes.NewReader(b))
	d.Strict = false
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		attr := func(n string) string {
			for _, a := range se.Attr {
				if strings.EqualFold(a.Name.Local, n) {
					return strings.TrimSpace(a.Value)
				}
			}
			return ""
		}
		switch strings.ToLower(se.Name.Local) {
		case "drv":
			info.Driver, info.DriverURL = attr("version"), attr("url")
		case "fw":
			pid, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(attr("pid")), "0x"), 16, 16)
			if err == nil {
				info.Firmware[uint16(pid)] = Firmware{Version: attr("version"), URL: attr("url")}
			}
		}
	}
	return info, nil
}

func toUTF8(b []byte) []byte {
	le := len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE
	be := len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF
	if !le && !be {
		return bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	}
	b = b[2:]
	u := make([]uint16, len(b)/2)
	for i := range u {
		if le {
			u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
		} else {
			u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
		}
	}
	return []byte(string(utf16.Decode(u)))
}

// Newer reports whether version a is newer than b. Versions are compared as
// hexadecimal numbers where both are, as the keyboards' release numbers,
// else part by part.
func Newer(a, b string) bool {
	clean := func(s string) string {
		s = strings.ToUpper(strings.TrimSpace(s))
		s = strings.TrimPrefix(s, "V")
		return strings.TrimPrefix(s, "0X")
	}
	a, b = clean(a), clean(b)
	x, e1 := strconv.ParseUint(strings.ReplaceAll(a, ".", ""), 16, 64)
	y, e2 := strconv.ParseUint(strings.ReplaceAll(b, ".", ""), 16, 64)
	if e1 == nil && e2 == nil && !strings.Contains(a+b, ".") {
		return x > y
	}
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(pa), len(pb)); i++ {
		var u, v int
		if i < len(pa) {
			u, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			v, _ = strconv.Atoi(pb[i])
		}
		if u != v {
			return u > v
		}
	}
	return false
}
