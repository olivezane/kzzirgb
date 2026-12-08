//go:build !windows

package audio

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os/exec"
	"runtime"
)

const rate = 44100

// commands lists the recorders tried in turn. On Linux they record the
// monitor of the default output; on macOS ffmpeg records the default input,
// which a loopback device such as BlackHole turns into the system output.
func commands() [][]string {
	if runtime.GOOS == "darwin" {
		return [][]string{{"ffmpeg", "-loglevel", "quiet", "-f", "avfoundation", "-i", ":0", "-ac", "1", "-ar", "44100", "-f", "f32le", "-"}}
	}
	return [][]string{
		{"parec", "--raw", "--format=float32le", "--channels=1", "--rate=44100", "--latency-msec=20", "-d", "@DEFAULT_MONITOR@"},
		{"pw-record", "--format", "f32", "--channels", "1", "--rate", "44100", "-P", "{ stream.capture.sink = true }", "-"},
		{"ffmpeg", "-loglevel", "quiet", "-f", "pulse", "-i", "default", "-ac", "1", "-ar", "44100", "-f", "f32le", "-"},
	}
}

func capture(ctx context.Context, sink Sink) error {
	for _, c := range commands() {
		if _, err := exec.LookPath(c[0]); err != nil {
			continue
		}
		cmd := exec.CommandContext(ctx, c[0], c[1:]...)
		out, err := cmd.StdoutPipe()
		if err != nil {
			return err
		}
		if err := cmd.Start(); err != nil {
			continue
		}
		buf := make([]byte, 4*512)
		samples := make([]float32, 512)
		for {
			n, err := io.ReadFull(out, buf)
			for i := 0; i < n/4; i++ {
				samples[i] = math.Float32frombits(binary.LittleEndian.Uint32(buf[4*i:]))
			}
			if n >= 4 {
				sink(samples[:n/4], rate)
			}
			if err != nil {
				cmd.Wait()
				if ctx.Err() != nil {
					return nil
				}
				return err
			}
		}
	}
	if runtime.GOOS == "darwin" {
		return errors.New("audio capture needs ffmpeg (brew install ffmpeg) and a loopback input such as BlackHole")
	}
	return errors.New("audio capture needs parec (PulseAudio) or pw-record (PipeWire)")
}
