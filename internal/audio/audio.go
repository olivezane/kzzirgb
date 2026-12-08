// Package audio listens to what the computer plays, for the music light
// effects, and turns it into frequency bands.
package audio

import (
	"context"
	"math"
	"math/cmplx"
	"sync"
)

// Sink receives mono samples in -1..1.
type Sink func(samples []float32, rate int)

// Capture listens to the system output until ctx ends.
func Capture(ctx context.Context, sink Sink) error { return capture(ctx, sink) }

// Analyzer keeps the latest samples and gives their spectrum in bands.
type Analyzer struct {
	mu   sync.Mutex
	buf  []float32
	rate int
	peak float64
}

const fftSize = 1024

func NewAnalyzer() *Analyzer {
	return &Analyzer{buf: make([]float32, 0, fftSize*2), rate: 48000, peak: 1e-3}
}

// Push is a Sink.
func (a *Analyzer) Push(s []float32, rate int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.rate = rate
	a.buf = append(a.buf, s...)
	if n := len(a.buf); n > fftSize {
		a.buf = append(a.buf[:0], a.buf[n-fftSize:]...)
	}
}

// Level is the loudness of the latest samples, 0..1, before gain.
func (a *Analyzer) Level() float64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	var sum float64
	for _, v := range a.buf {
		sum += float64(v) * float64(v)
	}
	if len(a.buf) == 0 {
		return 0
	}
	return math.Sqrt(sum / float64(len(a.buf)))
}

// Bands splits the spectrum of the latest samples into n bands spaced on a
// log scale from 40 Hz to 16 kHz, each 0..1. gain scales them; with auto the
// analyzer follows the loudness instead.
func (a *Analyzer) Bands(n int, gain float64, auto bool) []float64 {
	a.mu.Lock()
	if len(a.buf) < fftSize {
		a.mu.Unlock()
		return make([]float64, n)
	}
	x := make([]complex128, fftSize)
	for i, v := range a.buf[len(a.buf)-fftSize:] {
		w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/(fftSize-1))
		x[i] = complex(float64(v)*w, 0)
	}
	rate := a.rate
	a.mu.Unlock()
	fft(x)
	mag := make([]float64, fftSize/2)
	for i := range mag {
		mag[i] = cmplx.Abs(x[i]) / fftSize * 4
	}
	out := make([]float64, n)
	lo, hi := math.Log(40), math.Log(16000)
	for b := 0; b < n; b++ {
		f0 := math.Exp(lo + (hi-lo)*float64(b)/float64(n))
		f1 := math.Exp(lo + (hi-lo)*float64(b+1)/float64(n))
		i0 := int(f0 * fftSize / float64(rate))
		i1 := max(int(f1*fftSize/float64(rate)), i0+1)
		var m float64
		for i := i0; i < i1 && i < len(mag); i++ {
			m = max(m, mag[i])
		}
		// Weigh the treble up: music has less energy there.
		out[b] = m * (1 + 2*float64(b)/float64(n))
	}
	if auto {
		top := 0.0
		for _, v := range out {
			top = max(top, v)
		}
		a.mu.Lock()
		a.peak = max(top, a.peak*0.995, 1e-3)
		gain = 0.9 / a.peak
		a.mu.Unlock()
	} else {
		gain *= 8
	}
	for i := range out {
		out[i] = min(out[i]*gain, 1)
	}
	return out
}

func fft(x []complex128) {
	n := len(x)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		w := cmplx.Exp(complex(0, -2*math.Pi/float64(size)))
		for start := 0; start < n; start += size {
			wk := complex(1, 0)
			for k := 0; k < size/2; k++ {
				u, v := x[start+k], x[start+k+size/2]*wk
				x[start+k], x[start+k+size/2] = u+v, u-v
				wk *= w
			}
		}
	}
}
