// Package assets decodes the subset of Rafkill's original formats used by the port.
package assets

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"io"
)

var be = binary.BigEndian
var le = binary.LittleEndian

type Object struct {
	Kind string
	Data []byte
}

// unpack decodes Allegro's LZSS packfile stream (4 KiB ring, LSB-first flags).
func unpack(src []byte) ([]byte, error) {
	var ring [4096]byte
	pos := len(ring) - 18
	var dst []byte
	put := func(b byte) { dst = append(dst, b); ring[pos] = b; pos = (pos + 1) & 4095 }
	for len(src) > 0 {
		flags := src[0]
		src = src[1:]
		for bit := byte(1); bit != 0 && len(src) > 0; bit <<= 1 {
			if flags&bit != 0 {
				put(src[0])
				src = src[1:]
				continue
			}
			if len(src) < 2 {
				return nil, io.ErrUnexpectedEOF
			}
			offset := int(src[0]) | int(src[1]&0xf0)<<4
			for k := 0; k < int(src[1]&15)+3; k++ {
				put(ring[(offset+k)&4095])
			}
			src = src[2:]
		}
	}
	return dst, nil
}

// Archive reads the named-file format, preserving object indices from raptor.h.
func Archive(src []byte) ([]Object, error) {
	if len(src) >= 4 && string(src[:4]) == "slh!" {
		var err error
		src, err = unpack(src[4:])
		if err != nil {
			return nil, err
		}
	}
	if len(src) < 8 || string(src[:4]) != "ALL." {
		return nil, fmt.Errorf("not an Allegro datafile")
	}
	count := int(be.Uint32(src[4:8]))
	src = src[8:]
	var out []Object
	for len(out) < count {
		if len(src) < 12 {
			return nil, io.ErrUnexpectedEOF
		}
		kind := string(src[:4])
		packed, size := int(be.Uint32(src[4:8])), int(int32(be.Uint32(src[8:12])))
		src = src[12:]
		if kind == "prop" {
			if size < 0 || size > len(src) {
				return nil, io.ErrUnexpectedEOF
			}
			src = src[size:]
			continue
		}
		if packed < 0 || packed > len(src) {
			return nil, io.ErrUnexpectedEOF
		}
		data := src[:packed]
		src = src[packed:]
		if size < 0 {
			var err error
			data, err = unpack(data)
			if err != nil {
				return nil, err
			}
			size = -size
		}
		if len(data) != size {
			return nil, fmt.Errorf("invalid %s chunk size", kind)
		}
		out = append(out, Object{kind, data})
	}
	return out, nil
}

// Sprite decodes Allegro RGB565 and removes its magenta mask color.
func Sprite(src []byte) (*image.RGBA, error) {
	if len(src) < 6 || be.Uint16(src) != 16 {
		return nil, fmt.Errorf("expected 16-bit Allegro bitmap")
	}
	w, h := int(be.Uint16(src[2:])), int(be.Uint16(src[4:]))
	if w == 0 || h == 0 || (len(src)-6)/2 != w*h {
		return nil, fmt.Errorf("invalid bitmap dimensions")
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		p := le.Uint16(src[6+i*2:])
		if p == 0xf81f {
			continue
		}
		r, g, b := byte(p>>11), byte(p>>5&63), byte(p&31)
		copy(img.Pix[4*i:], []byte{r<<3 | r>>2, g<<2 | g>>4, b<<3 | b>>2, 255})
	}
	return img, nil
}

// Sample returns signed little-endian stereo PCM and its original sample rate.
func Sample(src []byte) ([]byte, int, error) {
	if len(src) < 8 {
		return nil, 0, io.ErrUnexpectedEOF
	}
	bits, hz, n := int(be.Uint16(src)), int(be.Uint16(src[2:])), int(be.Uint32(src[4:]))
	src = src[8:]
	if (bits != 8 && bits != 16) || hz == 0 || len(src)/(bits/8) != n {
		return nil, 0, fmt.Errorf("invalid mono Allegro sample")
	}
	dst := make([]byte, n*4)
	for i := 0; i < n; i++ {
		value := uint16(src[i]^0x80) << 8
		if bits == 16 {
			value = le.Uint16(src[2*i:]) ^ 0x8000
		}
		le.PutUint16(dst[4*i:], value)
		le.PutUint16(dst[4*i+2:], value)
	}
	return dst, hz, nil
}

// PCX handles the 24-bit, planar RLE images shipped with Rafkill.
func PCX(src []byte) (*image.RGBA, error) {
	if len(src) < 128 || src[0] != 10 || src[2] != 1 || src[3] != 8 || src[65] != 3 {
		return nil, fmt.Errorf("expected 24-bit RLE PCX")
	}
	w := int(le.Uint16(src[8:])) - int(le.Uint16(src[4:])) + 1
	h := int(le.Uint16(src[10:])) - int(le.Uint16(src[6:])) + 1
	stride := int(le.Uint16(src[66:]))
	if w < 1 || h < 1 || w > 2048 || h > 2048 || stride < w || stride > 4096 {
		return nil, fmt.Errorf("invalid PCX dimensions")
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	row := make([]byte, 3*stride)
	src = src[128:]
	for y := 0; y < h; y++ {
		for x := 0; x < len(row); {
			if len(src) == 0 {
				return nil, io.ErrUnexpectedEOF
			}
			b := src[0]
			src = src[1:]
			n := 1
			if b&0xc0 == 0xc0 {
				n = int(b & 63)
				if n == 0 || n > len(row)-x || len(src) == 0 {
					return nil, fmt.Errorf("invalid PCX run")
				}
				b = src[0]
				src = src[1:]
			}
			for range n {
				row[x] = b
				x++
			}
		}
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{row[x], row[x+stride], row[x+2*stride], 255})
		}
	}
	return img, nil
}

const Width, Height = 640, 480

// PCK decodes the game's palette-indexed scrolling backgrounds.
func PCK(src []byte, first, last color.RGBA) (*image.RGBA, error) {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	var palette [128][4]byte
	mix := func(a, b byte, i int) byte { return byte((int(a)*(128-i) + int(b)*i) / 128) }
	for i := range palette {
		palette[i] = [4]byte{mix(first.R, last.R, i), mix(first.G, last.G, i), mix(first.B, last.B, i), 255}
	}
	previous := 0
	for at := 0; at < Width*Height; {
		if len(src) == 0 {
			// The shipped PCKs omit between one and ten final pixels.
			if Width*Height-at > 10 {
				return nil, io.ErrUnexpectedEOF
			}
			for ; at < Width*Height; at++ {
				copy(img.Pix[at*4:], palette[previous][:])
			}
			break
		}
		n, index := 1, int(src[0])-128
		src = src[1:]
		if index < 0 {
			n = index + 128
			if len(src) == 0 {
				return nil, io.ErrUnexpectedEOF
			}
			index = int(src[0])
			src = src[1:]
		}
		if index >= 128 || n > Width*Height-at {
			return nil, fmt.Errorf("invalid PCK run")
		}
		previous = index
		for range n {
			copy(img.Pix[at*4:], palette[index][:])
			at++
		}
	}
	return img, nil
}
