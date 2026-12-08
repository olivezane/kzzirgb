//go:build !windows && !linux && !darwin

package hid

func enumerate(uint16) ([]Info, error) { return nil, ErrUnsupported }

func open(Info) (Device, error) { return nil, ErrUnsupported }
