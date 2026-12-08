// Package hid reaches HID devices through feature reports, without cgo:
// hid.dll and setupapi on Windows, hidraw on Linux and IOKit on macOS.
package hid

import (
	"errors"
	"fmt"
	"sort"
)

// Info describes one top-level collection of a HID device. On Windows every
// collection has its own path; on Linux and macOS the collections of an
// interface share it.
type Info struct {
	Path       string
	VID, PID   uint16
	Release    uint16
	Product    string
	Interface  int // -1 when unknown
	UsagePage  uint16
	Usage      uint16
	FeatureLen int    // bytes of the longest feature report, report ID included
	ReportIDs  []byte // the IDs of its feature reports
}

func (i Info) String() string {
	return fmt.Sprintf("%04X:%04X if%d page %04X usage %04X feature %d ids %v", i.VID, i.PID, i.Interface, i.UsagePage, i.Usage, i.FeatureLen, i.ReportIDs)
}

// Device is an open HID collection.
type Device interface {
	// SetFeature sends a feature report; b[0] is the report ID.
	SetFeature(b []byte) error
	// GetFeature reads a feature report into b, whose b[0] names the report ID.
	GetFeature(b []byte) (int, error)
	Close() error
}

// ErrUnsupported is returned on systems without a HID back end.
var ErrUnsupported = errors.New("hid: not supported on this system")

// Enumerate lists the collections of the devices with the vendor ID vid
// (0 for every vendor).
func Enumerate(vid uint16) ([]Info, error) {
	list, err := enumerate(vid)
	sort.SliceStable(list, func(a, b int) bool {
		if list[a].PID != list[b].PID {
			return list[a].PID < list[b].PID
		}
		return list[a].Path < list[b].Path
	})
	return list, err
}

// Open opens the collection i.
func Open(i Info) (Device, error) { return open(i) }
