//go:build !windows

// mkgif: builds a looping GIF from still images. Used by the Create GIF Quick Action on Mac.
// Usage: mkgif -delay <hundredths> -o out.gif image1 image2 ...
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	delay := flag.Int("delay", 50, "hundredths of a second per frame")
	out := flag.String("o", "", "output file")
	flag.Parse()
	if *out == "" || flag.NArg() < 2 {
		fmt.Fprintln(os.Stderr, "need -o and at least two images")
		os.Exit(1)
	}
	if err := build(flag.Args(), *delay, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
