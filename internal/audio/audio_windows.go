package audio

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// WASAPI loopback capture through COM, without cgo.

type guid struct {
	a uint32
	b uint16
	c uint16
	d [8]byte
}

var (
	clsidMMDeviceEnumerator = guid{0xBCDE0395, 0xE52F, 0x467C, [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidIMMDeviceEnumerator  = guid{0xA95664D2, 0x9614, 0x4F35, [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidIAudioClient         = guid{0x1CB9AD4C, 0xDBFA, 0x4C32, [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	iidIAudioCaptureClient  = guid{0xC8ADBD64, 0xE71E, 0x48A0, [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}

	ole32            = syscall.NewLazyDLL("ole32.dll")
	coInitializeEx   = ole32.NewProc("CoInitializeEx")
	coUninitialize   = ole32.NewProc("CoUninitialize")
	coCreateInstance = ole32.NewProc("CoCreateInstance")
	coTaskMemFree    = ole32.NewProc("CoTaskMemFree")
)

type waveFormat struct {
	Tag           uint16
	Channels      uint16
	SamplesPerSec uint32
	AvgBytes      uint32
	BlockAlign    uint16
	Bits          uint16
	Size          uint16
}

// call invokes method i of a COM object.
func call(obj uintptr, i int, args ...uintptr) uintptr {
	// obj points to the object, whose first word points to its methods.
	self := *(*unsafe.Pointer)(unsafe.Pointer(&obj))
	vtbl := *(**[64]uintptr)(self)
	fn := vtbl[i]
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

func release(obj uintptr) {
	if obj != 0 {
		call(obj, 2)
	}
}

func hr(what string, r uintptr) error {
	if int32(r) < 0 {
		return fmt.Errorf("%s: 0x%08X", what, uint32(r))
	}
	return nil
}

func capture(ctx context.Context, sink Sink) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	coInitializeEx.Call(0, 0) // multithreaded
	defer coUninitialize.Call()

	var enum, dev, client, capt uintptr
	defer func() { release(capt); release(client); release(dev); release(enum) }()
	r, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, 0x17,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enum)))
	if err := hr("CoCreateInstance", r); err != nil {
		return err
	}
	if err := hr("GetDefaultAudioEndpoint", call(enum, 4, 0, 0, uintptr(unsafe.Pointer(&dev)))); err != nil {
		return err
	}
	if err := hr("Activate", call(dev, 3, uintptr(unsafe.Pointer(&iidIAudioClient)), 0x17, 0, uintptr(unsafe.Pointer(&client)))); err != nil {
		return err
	}
	var pwfx *waveFormat
	if err := hr("GetMixFormat", call(client, 8, uintptr(unsafe.Pointer(&pwfx)))); err != nil {
		return err
	}
	defer coTaskMemFree.Call(uintptr(unsafe.Pointer(pwfx)))
	const loopback = 0x00020000
	if err := hr("Initialize", call(client, 3, 0, loopback, 2000000, 0, uintptr(unsafe.Pointer(pwfx)), 0)); err != nil {
		return err
	}
	if err := hr("GetService", call(client, 14, uintptr(unsafe.Pointer(&iidIAudioCaptureClient)), uintptr(unsafe.Pointer(&capt)))); err != nil {
		return err
	}
	if err := hr("Start", call(client, 10)); err != nil {
		return err
	}
	defer call(client, 11)

	ch := int(pwfx.Channels)
	bits := int(pwfx.Bits)
	isFloat := pwfx.Tag == 3 || (pwfx.Tag == 0xFFFE && bits == 32)
	rate := int(pwfx.SamplesPerSec)
	var mono []float32
	for ctx.Err() == nil {
		time.Sleep(10 * time.Millisecond)
		for {
			var n uint32
			if err := hr("GetNextPacketSize", call(capt, 5, uintptr(unsafe.Pointer(&n)))); err != nil {
				return err
			}
			if n == 0 {
				break
			}
			var data uintptr
			var frames, flags uint32
			if err := hr("GetBuffer", call(capt, 3, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&frames)),
				uintptr(unsafe.Pointer(&flags)), 0, 0)); err != nil {
				return err
			}
			mono = mono[:0]
			silent := flags&0x2 != 0
			var buf []byte
			if data != 0 {
				buf = unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&data))), int(frames)*ch*bits/8)
			}
			for f := 0; f < int(frames); f++ {
				var s float32
				if !silent && buf != nil {
					for c := 0; c < ch; c++ {
						off := (f*ch + c) * bits / 8
						switch {
						case isFloat:
							s += math.Float32frombits(binary.LittleEndian.Uint32(buf[off:]))
						case bits == 16:
							s += float32(int16(binary.LittleEndian.Uint16(buf[off:]))) / 32768
						case bits == 32:
							s += float32(int32(binary.LittleEndian.Uint32(buf[off:]))) / 2147483648
						}
					}
					s /= float32(ch)
				}
				mono = append(mono, s)
			}
			call(capt, 4, uintptr(frames))
			sink(mono, rate)
		}
	}
	return nil
}
