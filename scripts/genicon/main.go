// Command genicon renders the Smuggle app icon as a 1024×1024 PNG: a rounded
// square in the brand green on a transparent canvas (macOS does not round icon
// art itself). Stdlib-only so it runs via `go run` without a module.
//
// Usage: go run scripts/genicon/main.go <out.png>
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: genicon <out.png>")
		os.Exit(2)
	}
	const size = 1024
	// Brand green (matches the tray "ok" dot), opaque.
	fill := color.RGBA{52, 199, 89, 255}
	// Art fills ~88% of the canvas with a generous corner radius, per Apple's
	// macOS icon grid.
	const inset = size * 0.06
	radius := (size - 2*inset) * 0.225

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	minX, minY := inset, inset
	maxX, maxY := size-inset, size-inset
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if a := roundedRectCoverage(float64(x)+0.5, float64(y)+0.5, minX, minY, maxX, maxY, radius); a > 0 {
				c := fill
				c.A = uint8(float64(fill.A) * a)
				img.SetRGBA(x, y, c)
			}
		}
	}
	f, err := os.Create(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// roundedRectCoverage returns 1 inside a rounded rectangle, 0 outside, and a
// fractional value within ~1px of the edge for anti-aliasing.
func roundedRectCoverage(px, py, minX, minY, maxX, maxY, r float64) float64 {
	// Distance from point to the rounded-rect boundary (negative inside).
	cx := math.Max(minX+r, math.Min(px, maxX-r))
	cy := math.Max(minY+r, math.Min(py, maxY-r))
	dx := px - cx
	dy := py - cy
	dist := math.Sqrt(dx*dx+dy*dy) - r
	if dist <= -0.5 {
		return 1
	}
	if dist >= 0.5 {
		return 0
	}
	return 0.5 - dist
}
