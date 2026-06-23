package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// iconBytes generates a 22×22 filled circle PNG for the given state.
// States: "ok" (green), "warn" (orange), "error" (red), anything else (gray).
func iconBytes(state string) []byte {
	const size = 22
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	var c color.RGBA
	switch state {
	case "ok":
		c = color.RGBA{52, 199, 89, 255}
	case "warn":
		c = color.RGBA{255, 159, 10, 255}
	case "error":
		c = color.RGBA{255, 69, 58, 255}
	default:
		c = color.RGBA{142, 142, 147, 255}
	}
	cx := float64(size)/2 - 0.5
	cy := float64(size)/2 - 0.5
	r := float64(size)/2 - 2.0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist <= r {
				alpha := uint8(255)
				if dist > r-1 {
					alpha = uint8((r - dist) * 255)
				}
				img.Set(x, y, color.RGBA{c.R, c.G, c.B, alpha})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
