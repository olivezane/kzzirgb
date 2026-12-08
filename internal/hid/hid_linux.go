package hid

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

func enumerate(vid uint16) ([]Info, error) {
	nodes, err := filepath.Glob("/sys/class/hidraw/hidraw*")
	if err != nil {
		return nil, err
	}
	var out []Info
	for _, n := range nodes {
		f, err := os.Open(filepath.Join(n, "device", "uevent"))
		if err != nil {
			continue
		}
		var v, p uint64
		var name string
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			k, val, _ := strings.Cut(sc.Text(), "=")
			switch k {
			case "HID_ID": // bus:vendor:product
				parts := strings.Split(val, ":")
				if len(parts) == 3 {
					v, _ = strconv.ParseUint(parts[1], 16, 32)
					p, _ = strconv.ParseUint(parts[2], 16, 32)
				}
			case "HID_NAME":
				name = val
			}
		}
		f.Close()
		if vid != 0 && uint16(v) != vid {
			continue
		}
		iface := -1
		// .../usb1/1-2/1-2:1.1/0003:258A:0253.0005 -> interface 1
		if real, err := filepath.EvalSymlinks(filepath.Join(n, "device")); err == nil {
			up := filepath.Base(filepath.Dir(real))
			if i := strings.LastIndexByte(up, '.'); i >= 0 {
				if x, err := strconv.Atoi(up[i+1:]); err == nil {
					iface = x
				}
			}
		}
		desc, _ := os.ReadFile(filepath.Join(n, "device", "report_descriptor"))
		path := "/dev/" + filepath.Base(n)
		cols := ParseDescriptor(desc)
		if len(cols) == 0 {
			cols = []Collection{{}}
		}
		for _, c := range cols {
			out = append(out, Info{Path: path, VID: uint16(v), PID: uint16(p), Product: name, Interface: iface,
				UsagePage: c.UsagePage, Usage: c.Usage, FeatureLen: c.FeatureLen, ReportIDs: c.ReportIDs})
		}
	}
	return out, nil
}

type rawDevice struct{ f *os.File }

func open(i Info) (Device, error) {
	f, err := os.OpenFile(i.Path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	return &rawDevice{f}, nil
}

func ioc(nr, size uintptr) uintptr {
	const read, write = 2, 1
	return (read|write)<<30 | size<<16 | 'H'<<8 | nr
}

func (d *rawDevice) ioctl(nr uintptr, b []byte) (int, error) {
	r, _, errno := syscall.Syscall(syscall.SYS_IOCTL, d.f.Fd(), ioc(nr, uintptr(len(b))), uintptr(unsafe.Pointer(&b[0])))
	if errno != 0 {
		return 0, errno
	}
	return int(r), nil
}

func (d *rawDevice) SetFeature(b []byte) error { _, err := d.ioctl(0x06, b); return err }

func (d *rawDevice) GetFeature(b []byte) (int, error) { return d.ioctl(0x07, b) }

func (d *rawDevice) Close() error { return d.f.Close() }
