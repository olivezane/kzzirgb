package hid

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	modHID      = syscall.NewLazyDLL("hid.dll")
	modSetupAPI = syscall.NewLazyDLL("setupapi.dll")
	modKernel32 = syscall.NewLazyDLL("kernel32.dll")

	pHidDGetHidGuid         = modHID.NewProc("HidD_GetHidGuid")
	pHidDGetAttributes      = modHID.NewProc("HidD_GetAttributes")
	pHidDGetPreparsedData   = modHID.NewProc("HidD_GetPreparsedData")
	pHidDFreePreparsedData  = modHID.NewProc("HidD_FreePreparsedData")
	pHidDSetFeature         = modHID.NewProc("HidD_SetFeature")
	pHidDGetFeature         = modHID.NewProc("HidD_GetFeature")
	pHidDGetProductString   = modHID.NewProc("HidD_GetProductString")
	pHidPGetCaps            = modHID.NewProc("HidP_GetCaps")
	pHidPGetValueCaps       = modHID.NewProc("HidP_GetValueCaps")
	pHidPGetButtonCaps      = modHID.NewProc("HidP_GetButtonCaps")
	pSetupDiGetClassDevsW   = modSetupAPI.NewProc("SetupDiGetClassDevsW")
	pSetupDiEnumInterfaces  = modSetupAPI.NewProc("SetupDiEnumDeviceInterfaces")
	pSetupDiGetIfDetailW    = modSetupAPI.NewProc("SetupDiGetDeviceInterfaceDetailW")
	pSetupDiDestroyInfoList = modSetupAPI.NewProc("SetupDiDestroyDeviceInfoList")
	pCancelIo               = modKernel32.NewProc("CancelIo")
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type spDeviceInterfaceData struct {
	CbSize   uint32
	Class    guid
	Flags    uint32
	Reserved uintptr
}

type hiddAttributes struct {
	Size    uint32
	VID     uint16
	PID     uint16
	Version uint16
	_       uint16
}

type hidpCaps struct {
	Usage, UsagePage                                    uint16
	InputLen, OutputLen, FeatureLen                     uint16
	Reserved                                            [17]uint16
	LinkNodes                                           uint16
	InButtonCaps, InValueCaps, InDataIdx                uint16
	OutButtonCaps, OutValueCaps, OutDataIdx             uint16
	FeatureButtonCaps, FeatureValueCaps, FeatureDataIdx uint16
}

const (
	digcfPresent         = 0x02
	digcfDeviceInterface = 0x10
	hidpStatusSuccess    = 0x00110000
	hidpFeature          = 2
	capsSize             = 72 // HIDP_VALUE_CAPS and HIDP_BUTTON_CAPS
)

var reIface = regexp.MustCompile(`(?i)&mi_([0-9a-f]{2})`)

func enumerate(vid uint16) ([]Info, error) {
	if err := modHID.Load(); err != nil {
		return nil, err
	}
	var g guid
	pHidDGetHidGuid.Call(uintptr(unsafe.Pointer(&g)))
	set, _, err := pSetupDiGetClassDevsW.Call(uintptr(unsafe.Pointer(&g)), 0, 0, digcfPresent|digcfDeviceInterface)
	if set == 0 || set == ^uintptr(0) {
		return nil, fmt.Errorf("SetupDiGetClassDevs: %v", err)
	}
	defer pSetupDiDestroyInfoList.Call(set)
	var out []Info
	for idx := 0; ; idx++ {
		var d spDeviceInterfaceData
		d.CbSize = uint32(unsafe.Sizeof(d))
		r, _, _ := pSetupDiEnumInterfaces.Call(set, 0, uintptr(unsafe.Pointer(&g)), uintptr(idx), uintptr(unsafe.Pointer(&d)))
		if r == 0 {
			break
		}
		var need uint32
		pSetupDiGetIfDetailW.Call(set, uintptr(unsafe.Pointer(&d)), 0, 0, uintptr(unsafe.Pointer(&need)), 0)
		if need < 8 {
			continue
		}
		buf := make([]uint16, (need+1)/2+2)
		cb := uint32(8)
		if unsafe.Sizeof(uintptr(0)) == 4 {
			cb = 6
		}
		*(*uint32)(unsafe.Pointer(&buf[0])) = cb
		r, _, _ = pSetupDiGetIfDetailW.Call(set, uintptr(unsafe.Pointer(&d)), uintptr(unsafe.Pointer(&buf[0])), uintptr(need), 0, 0)
		if r == 0 {
			continue
		}
		path := syscall.UTF16ToString(buf[2:])
		lp := strings.ToLower(path)
		if vid != 0 && !strings.Contains(lp, fmt.Sprintf("vid_%04x", vid)) {
			continue
		}
		if info, ok := describe(path); ok && (vid == 0 || info.VID == vid) {
			out = append(out, info)
		}
	}
	return out, nil
}

func openHandle(path string, access uint32) (syscall.Handle, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return syscall.InvalidHandle, err
	}
	return syscall.CreateFile(p, access, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
}

func describe(path string) (Info, bool) {
	h, err := openHandle(path, 0)
	if err != nil {
		return Info{}, false
	}
	defer syscall.CloseHandle(h)
	var a hiddAttributes
	a.Size = uint32(unsafe.Sizeof(a))
	if r, _, _ := pHidDGetAttributes.Call(uintptr(h), uintptr(unsafe.Pointer(&a))); r == 0 {
		return Info{}, false
	}
	info := Info{Path: path, VID: a.VID, PID: a.PID, Release: a.Version, Interface: -1}
	if m := reIface.FindStringSubmatch(path); m != nil {
		n, _ := strconv.ParseInt(m[1], 16, 32)
		info.Interface = int(n)
	}
	var name [128]uint16
	if r, _, _ := pHidDGetProductString.Call(uintptr(h), uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)*2)); r != 0 {
		info.Product = syscall.UTF16ToString(name[:])
	}
	var pp uintptr
	if r, _, _ := pHidDGetPreparsedData.Call(uintptr(h), uintptr(unsafe.Pointer(&pp))); r == 0 {
		return info, true
	}
	defer pHidDFreePreparsedData.Call(pp)
	var c hidpCaps
	if r, _, _ := pHidPGetCaps.Call(pp, uintptr(unsafe.Pointer(&c))); uint32(r) != hidpStatusSuccess {
		return info, true
	}
	info.UsagePage, info.Usage, info.FeatureLen = c.UsagePage, c.Usage, int(c.FeatureLen)
	seen := map[byte]bool{}
	add := func(proc *syscall.LazyProc, n uint16) {
		if n == 0 {
			return
		}
		buf := make([]byte, int(n)*capsSize)
		cnt := n
		if r, _, _ := proc.Call(hidpFeature, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&cnt)), pp); uint32(r) != hidpStatusSuccess {
			return
		}
		for i := 0; i < int(cnt); i++ {
			id := buf[i*capsSize+2]
			if !seen[id] {
				seen[id] = true
				info.ReportIDs = append(info.ReportIDs, id)
			}
		}
	}
	add(pHidPGetValueCaps, c.FeatureValueCaps)
	add(pHidPGetButtonCaps, c.FeatureButtonCaps)
	return info, true
}

type winDevice struct{ h syscall.Handle }

func open(i Info) (Device, error) {
	h, err := openHandle(i.Path, syscall.GENERIC_READ|syscall.GENERIC_WRITE)
	if err != nil {
		return nil, err
	}
	return &winDevice{h}, nil
}

func (d *winDevice) SetFeature(b []byte) error {
	r, _, err := pHidDSetFeature.Call(uintptr(d.h), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if r == 0 {
		return fmt.Errorf("HidD_SetFeature: %v", err)
	}
	return nil
}

func (d *winDevice) GetFeature(b []byte) (int, error) {
	r, _, err := pHidDGetFeature.Call(uintptr(d.h), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if r == 0 {
		return 0, fmt.Errorf("HidD_GetFeature: %v", err)
	}
	return len(b), nil
}

func (d *winDevice) Close() error {
	pCancelIo.Call(uintptr(d.h))
	return syscall.CloseHandle(d.h)
}
