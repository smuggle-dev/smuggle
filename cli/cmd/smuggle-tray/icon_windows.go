//go:build windows

package main

import (
	"bytes"
	"encoding/binary"
	"image"
)

// iconBytes returns a 32×32 ICO for the Windows notification area. systray on
// Windows writes the bytes to a temp file and calls LoadImage, which requires
// genuine .ico data (a 32-bit BGRA DIB here), not PNG.
func iconBytes(state string) []byte {
	return encodeICO(iconImage(state, 32))
}

// encodeICO writes img as a single-image ICO containing an uncompressed 32-bit
// BGRA DIB (BITMAPINFOHEADER + bottom-up pixels + AND mask). This is the most
// broadly compatible icon format for LoadImage.
func encodeICO(img *image.RGBA) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	// XOR (color) data: 32bpp BGRA, rows bottom-up.
	xor := make([]byte, 0, w*h*4)
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			p := img.RGBAAt(x, y)
			xor = append(xor, p.B, p.G, p.R, p.A)
		}
	}
	// AND (mask): 1bpp, rows padded to 4 bytes, bottom-up. All zero → defer to
	// the alpha channel for transparency.
	rowBytes := ((w + 31) / 32) * 4
	andMask := make([]byte, rowBytes*h)

	const dibHeader = 40
	imgLen := dibHeader + len(xor) + len(andMask)

	var buf bytes.Buffer
	le := binary.LittleEndian
	// ICONDIR
	_ = binary.Write(&buf, le, uint16(0)) // reserved
	_ = binary.Write(&buf, le, uint16(1)) // type: 1 = icon
	_ = binary.Write(&buf, le, uint16(1)) // image count
	// ICONDIRENTRY
	buf.WriteByte(byte(w % 256))               // width (0 means 256)
	buf.WriteByte(byte(h % 256))               // height
	buf.WriteByte(0)                           // palette count
	buf.WriteByte(0)                           // reserved
	_ = binary.Write(&buf, le, uint16(1))      // color planes
	_ = binary.Write(&buf, le, uint16(32))     // bits per pixel
	_ = binary.Write(&buf, le, uint32(imgLen)) // bytes of image data
	_ = binary.Write(&buf, le, uint32(6+16))   // offset to image data
	// BITMAPINFOHEADER
	_ = binary.Write(&buf, le, uint32(dibHeader))
	_ = binary.Write(&buf, le, int32(w))
	_ = binary.Write(&buf, le, int32(h*2)) // combined XOR+AND height
	_ = binary.Write(&buf, le, uint16(1))  // planes
	_ = binary.Write(&buf, le, uint16(32)) // bpp
	_ = binary.Write(&buf, le, uint32(0))  // BI_RGB (uncompressed)
	_ = binary.Write(&buf, le, uint32(len(xor)))
	_ = binary.Write(&buf, le, int32(0)) // x ppm
	_ = binary.Write(&buf, le, int32(0)) // y ppm
	_ = binary.Write(&buf, le, uint32(0))
	_ = binary.Write(&buf, le, uint32(0))
	buf.Write(xor)
	buf.Write(andMask)
	return buf.Bytes()
}
