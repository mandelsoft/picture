// Command svg2png converts SVG files to PNG using a headless Chrome or
// Chromium browser. The browser is taken from the environment variable
// CHROME or searched at the usual locations.
//
//	svg2png [-scale f] input.svg output.png
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/mandelsoft/picture/pkg/backends/raster"
)

func main() {
	scale := flag.Float64("scale", 1, "device scale factor")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintf(os.Stderr, "usage: svg2png [-scale f] input.svg output.png\n")
		os.Exit(2)
	}
	if err := raster.Convert(flag.Arg(0), flag.Arg(1), *scale); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}
