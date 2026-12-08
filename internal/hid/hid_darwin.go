package hid

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	loadOnce sync.Once
	loadErr  error

	cfStringCreateWithCString func(alloc uintptr, s string, enc uint32) uintptr
	cfRelease                 func(uintptr)
	cfRetain                  func(uintptr) uintptr
	cfGetTypeID               func(uintptr) uintptr
	cfNumberGetTypeID         func() uintptr
	cfStringGetTypeID         func() uintptr
	cfDataGetTypeID           func() uintptr
	cfNumberGetValue          func(num uintptr, typ int32, out unsafe.Pointer) bool
	cfStringGetCString        func(s uintptr, buf unsafe.Pointer, size int, enc uint32) bool
	cfDataGetLength           func(uintptr) int
	cfDataGetBytePtr          func(uintptr) unsafe.Pointer
	cfSetGetCount             func(uintptr) int
	cfSetGetValues            func(set uintptr, values unsafe.Pointer)

	ioHIDManagerCreate            func(alloc uintptr, opts uint32) uintptr
	ioHIDManagerSetDeviceMatching func(mgr, dict uintptr)
	ioHIDManagerCopyDevices       func(mgr uintptr) uintptr
	ioHIDDeviceGetProperty        func(dev, key uintptr) uintptr
	ioHIDDeviceOpen               func(dev uintptr, opts uint32) int32
	ioHIDDeviceClose              func(dev uintptr, opts uint32) int32
	ioHIDDeviceSetReport          func(dev uintptr, typ int32, id int, buf unsafe.Pointer, n int) int32
	ioHIDDeviceGetReport          func(dev uintptr, typ int32, id int, buf unsafe.Pointer, n *int) int32
	ioHIDDeviceGetService         func(dev uintptr) uint32
	ioRegistryEntryGetID          func(entry uint32, id *uint64) int32

	mu      sync.Mutex
	devices = map[string]uintptr{} // path -> retained IOHIDDeviceRef
)

const (
	utf8Enc         = 0x08000100
	numberSInt32    = 3
	reportFeature   = 2
	kIOReturnSucces = 0
)

func load() error {
	loadOnce.Do(func() {
		cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_GLOBAL|purego.RTLD_NOW)
		if err != nil {
			loadErr = err
			return
		}
		io, err := purego.Dlopen("/System/Library/Frameworks/IOKit.framework/IOKit", purego.RTLD_GLOBAL|purego.RTLD_NOW)
		if err != nil {
			loadErr = err
			return
		}
		purego.RegisterLibFunc(&cfStringCreateWithCString, cf, "CFStringCreateWithCString")
		purego.RegisterLibFunc(&cfRelease, cf, "CFRelease")
		purego.RegisterLibFunc(&cfRetain, cf, "CFRetain")
		purego.RegisterLibFunc(&cfGetTypeID, cf, "CFGetTypeID")
		purego.RegisterLibFunc(&cfNumberGetTypeID, cf, "CFNumberGetTypeID")
		purego.RegisterLibFunc(&cfStringGetTypeID, cf, "CFStringGetTypeID")
		purego.RegisterLibFunc(&cfDataGetTypeID, cf, "CFDataGetTypeID")
		purego.RegisterLibFunc(&cfNumberGetValue, cf, "CFNumberGetValue")
		purego.RegisterLibFunc(&cfStringGetCString, cf, "CFStringGetCString")
		purego.RegisterLibFunc(&cfDataGetLength, cf, "CFDataGetLength")
		purego.RegisterLibFunc(&cfDataGetBytePtr, cf, "CFDataGetBytePtr")
		purego.RegisterLibFunc(&cfSetGetCount, cf, "CFSetGetCount")
		purego.RegisterLibFunc(&cfSetGetValues, cf, "CFSetGetValues")
		purego.RegisterLibFunc(&ioHIDManagerCreate, io, "IOHIDManagerCreate")
		purego.RegisterLibFunc(&ioHIDManagerSetDeviceMatching, io, "IOHIDManagerSetDeviceMatching")
		purego.RegisterLibFunc(&ioHIDManagerCopyDevices, io, "IOHIDManagerCopyDevices")
		purego.RegisterLibFunc(&ioHIDDeviceGetProperty, io, "IOHIDDeviceGetProperty")
		purego.RegisterLibFunc(&ioHIDDeviceOpen, io, "IOHIDDeviceOpen")
		purego.RegisterLibFunc(&ioHIDDeviceClose, io, "IOHIDDeviceClose")
		purego.RegisterLibFunc(&ioHIDDeviceSetReport, io, "IOHIDDeviceSetReport")
		purego.RegisterLibFunc(&ioHIDDeviceGetReport, io, "IOHIDDeviceGetReport")
		purego.RegisterLibFunc(&ioHIDDeviceGetService, io, "IOHIDDeviceGetService")
		purego.RegisterLibFunc(&ioRegistryEntryGetID, io, "IORegistryEntryGetRegistryEntryID")
	})
	return loadErr
}

func property(dev uintptr, key string) uintptr {
	k := cfStringCreateWithCString(0, key, utf8Enc)
	defer cfRelease(k)
	return ioHIDDeviceGetProperty(dev, k)
}

func intProperty(dev uintptr, key string) int {
	v := property(dev, key)
	if v == 0 || cfGetTypeID(v) != cfNumberGetTypeID() {
		return 0
	}
	var n int32
	cfNumberGetValue(v, numberSInt32, unsafe.Pointer(&n))
	return int(n)
}

func stringProperty(dev uintptr, key string) string {
	v := property(dev, key)
	if v == 0 || cfGetTypeID(v) != cfStringGetTypeID() {
		return ""
	}
	buf := make([]byte, 256)
	if !cfStringGetCString(v, unsafe.Pointer(&buf[0]), len(buf), utf8Enc) {
		return ""
	}
	for i, c := range buf {
		if c == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}

func dataProperty(dev uintptr, key string) []byte {
	v := property(dev, key)
	if v == 0 || cfGetTypeID(v) != cfDataGetTypeID() {
		return nil
	}
	n := cfDataGetLength(v)
	p := cfDataGetBytePtr(v)
	if n <= 0 || p == nil {
		return nil
	}
	return append([]byte(nil), unsafe.Slice((*byte)(p), n)...)
}

func enumerate(vid uint16) ([]Info, error) {
	if err := load(); err != nil {
		return nil, err
	}
	mgr := ioHIDManagerCreate(0, 0)
	if mgr == 0 {
		return nil, fmt.Errorf("IOHIDManagerCreate failed")
	}
	defer cfRelease(mgr)
	ioHIDManagerSetDeviceMatching(mgr, 0)
	set := ioHIDManagerCopyDevices(mgr)
	if set == 0 {
		return nil, nil
	}
	defer cfRelease(set)
	n := cfSetGetCount(set)
	refs := make([]uintptr, n)
	if n > 0 {
		cfSetGetValues(set, unsafe.Pointer(&refs[0]))
	}
	mu.Lock()
	defer mu.Unlock()
	var out []Info
	for _, dev := range refs {
		v := intProperty(dev, "VendorID")
		if vid != 0 && uint16(v) != vid {
			continue
		}
		var id uint64
		ioRegistryEntryGetID(ioHIDDeviceGetService(dev), &id)
		path := fmt.Sprintf("DevSrvsID:%d", id)
		if old, ok := devices[path]; ok {
			cfRelease(old)
		}
		devices[path] = cfRetain(dev)
		base := Info{Path: path, VID: uint16(v), PID: uint16(intProperty(dev, "ProductID")),
			Release: uint16(intProperty(dev, "VersionNumber")), Product: stringProperty(dev, "Product"), Interface: -1}
		cols := ParseDescriptor(dataProperty(dev, "ReportDescriptor"))
		if len(cols) == 0 {
			base.UsagePage = uint16(intProperty(dev, "PrimaryUsagePage"))
			base.Usage = uint16(intProperty(dev, "PrimaryUsage"))
			base.FeatureLen = intProperty(dev, "MaxFeatureReportSize")
			out = append(out, base)
			continue
		}
		for _, c := range cols {
			i := base
			i.UsagePage, i.Usage, i.FeatureLen, i.ReportIDs = c.UsagePage, c.Usage, c.FeatureLen, c.ReportIDs
			out = append(out, i)
		}
	}
	return out, nil
}

type macDevice struct{ dev uintptr }

func open(i Info) (Device, error) {
	if err := load(); err != nil {
		return nil, err
	}
	mu.Lock()
	dev, ok := devices[i.Path]
	mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("hid: %s is gone", i.Path)
	}
	if r := ioHIDDeviceOpen(dev, 0); r != kIOReturnSucces {
		return nil, fmt.Errorf("IOHIDDeviceOpen: 0x%x", uint32(r))
	}
	return &macDevice{dev}, nil
}

func (d *macDevice) SetFeature(b []byte) error {
	buf, id := b, int(b[0])
	if id == 0 {
		buf = b[1:]
	}
	if r := ioHIDDeviceSetReport(d.dev, reportFeature, id, unsafe.Pointer(&buf[0]), len(buf)); r != kIOReturnSucces {
		return fmt.Errorf("IOHIDDeviceSetReport: 0x%x", uint32(r))
	}
	return nil
}

func (d *macDevice) GetFeature(b []byte) (int, error) {
	buf, id := b, int(b[0])
	if id == 0 {
		buf = b[1:]
	}
	n := len(buf)
	if r := ioHIDDeviceGetReport(d.dev, reportFeature, id, unsafe.Pointer(&buf[0]), &n); r != kIOReturnSucces {
		return 0, fmt.Errorf("IOHIDDeviceGetReport: 0x%x", uint32(r))
	}
	if id == 0 {
		n++
	}
	return n, nil
}

func (d *macDevice) Close() error {
	ioHIDDeviceClose(d.dev, 0)
	return nil
}
