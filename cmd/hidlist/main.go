package main

import (
	"fmt"
	"os"

	"kzzirgb/internal/device"
)

// Probes the connected keyboards: reads their settings block.
func main() {
	list, err := device.Scan()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for _, f := range list {
		fmt.Printf("%s (%04X) fw=%d %s\n", f.Model.Name, f.Model.PID, f.Model.Fw, f.Info)
		k, err := device.Open(f)
		if err != nil {
			fmt.Println(" open:", err)
			continue
		}
		c, err := k.ReadConfig()
		fmt.Printf(" config: % x\n err: %v\n", c, err)
		k.Close()
	}
}
