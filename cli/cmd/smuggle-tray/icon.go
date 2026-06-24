package main

import (
	"image"
	"image/color"
	"math"
)

// iconColor maps a status state to its menu-bar dot color.
// States: "ok" (green), "warn" (orange), "error" (red), anything else (gray).
func iconColor(state string) color.RGBA {
	switch state {
	case "ok":
		return color.RGBA{52, 199, 89, 255}
	case "warn":
		return color.RGBA{255, 159, 10, 255}
	case "error":
		return color.RGBA{255, 69, 58, 255}
	default:
		return color.RGBA{142, 142, 147, 255}
	}
}

// iconImage renders a filled, anti-aliased circle of the state color at the
// given square size. Platform-specific files encode it (PNG on macOS/Linux,
// ICO on Windows).
func iconImage(state string, size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	c := iconColor(state)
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
				img.SetRGBA(x, y, color.RGBA{c.R, c.G, c.B, alpha})
			}
		}
	}
	return img
}
