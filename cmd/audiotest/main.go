package main

import (
	"context"
	"fmt"
	"time"

	"kzzirgb/internal/audio"
)

func main() {
	a := audio.NewAnalyzer()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	n := 0
	err := audio.Capture(ctx, func(s []float32, r int) { n += len(s); a.Push(s, r) })
	fmt.Println("err:", err, "samples:", n, "level:", a.Level(), "bands:", a.Bands(8, 1, true))
}
