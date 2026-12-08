package hid

// Collection is a top-level collection read from a report descriptor.
type Collection struct {
	UsagePage, Usage uint16
	FeatureLen       int // bytes, report ID included
	ReportIDs        []byte
}

// ParseDescriptor splits a HID report descriptor into its top-level
// collections, with the length of each one's longest feature report, as
// Windows reports them in HIDP_CAPS.
func ParseDescriptor(d []byte) []Collection {
	var (
		out        []Collection
		cur        *Collection
		depth      int
		usagePage  uint32
		usage      uint32
		reportID   byte
		reportSize uint32
		reportCnt  uint32
		stack      [][4]uint32
		bits       = map[byte]uint32{}
		usesIDs    bool
	)
	finish := func() {
		if cur == nil {
			return
		}
		max := uint32(0)
		for id, b := range bits {
			if b > max {
				max = b
			}
			found := false
			for _, x := range cur.ReportIDs {
				found = found || x == id
			}
			if !found {
				cur.ReportIDs = append(cur.ReportIDs, id)
			}
		}
		if max > 0 {
			cur.FeatureLen = int((max+7)/8) + 1 // Windows counts the ID byte even when IDs are not used
		}
		out = append(out, *cur)
		cur = nil
		bits = map[byte]uint32{}
	}
	for i := 0; i < len(d); {
		prefix := d[i]
		if prefix == 0xFE { // long item
			if i+1 >= len(d) {
				break
			}
			i += 3 + int(d[i+1])
			continue
		}
		size := int(prefix & 3)
		if size == 3 {
			size = 4
		}
		if i+1+size > len(d) {
			break
		}
		var v uint32
		for k := 0; k < size; k++ {
			v |= uint32(d[i+1+k]) << (8 * k)
		}
		tag, typ := prefix>>4, (prefix>>2)&3
		i += 1 + size
		switch typ {
		case 0: // main
			switch tag {
			case 0xA: // collection
				if depth == 0 {
					finish()
					cur = &Collection{UsagePage: uint16(usagePage), Usage: uint16(usage)}
				}
				depth++
			case 0xC: // end collection
				depth--
				if depth == 0 {
					finish()
				}
			case 0xB: // feature
				if cur != nil {
					bits[reportID] += reportSize * reportCnt
				}
			}
			usage = 0
		case 1: // global
			switch tag {
			case 0x0:
				usagePage = v
			case 0x7:
				reportSize = v
			case 0x8:
				reportID = byte(v)
				usesIDs = true
			case 0x9:
				reportCnt = v
			case 0xA: // push
				stack = append(stack, [4]uint32{usagePage, reportSize, reportCnt, uint32(reportID)})
			case 0xB: // pop
				if n := len(stack); n > 0 {
					s := stack[n-1]
					stack = stack[:n-1]
					usagePage, reportSize, reportCnt, reportID = s[0], s[1], s[2], byte(s[3])
				}
			}
		case 2: // local
			if tag == 0x0 && usage == 0 {
				if size == 4 {
					usagePage = v >> 16
				}
				usage = v & 0xFFFF
			}
		}
	}
	finish()
	_ = usesIDs
	return out
}
