//go:build !windows

package main

import (
	"bytes"
	"image/png"
)

// iconBytes returns a 22×22 PNG for the macOS/Linux menu bar.
func iconBytes(state string) []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, iconImage(state, 22))
	return buf.Bytes()
}
