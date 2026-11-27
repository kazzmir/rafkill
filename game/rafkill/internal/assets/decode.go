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
	Name string
	Data []byte
}

// unpack decodes Allegro's LZSS packfile stream (4 KiB ring, LSB-first flags).
func unpack(src []byte) ([]byte, error) {
	var ring [4096]byte
	pos := len(ring) - 18
	var dst []byte
	put := func(value byte) { dst = append(dst, value); ring[pos] = value; pos = (pos + 1) & 4095 }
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
			for step := 0; step < int(src[1]&15)+3; step++ {
				put(ring[(offset+step)&4095])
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
	if len(src) >= 4 && string(src[:4]) == "slh." {
		src = src[4:] // Allegro's uncompressed packfile header.
	}
	if len(src) < 8 || string(src[:4]) != "ALL." {
		return nil, fmt.Errorf("not an Allegro datafile")
	}
	count := int(be.Uint32(src[4:8]))
	src = src[8:]
	var out []Object
	var name string
	for len(out) < count {
		if len(src) < 12 {
			return nil, io.ErrUnexpectedEOF
		}
		kind := string(src[:4])
		property := string(src[4:8])
		packed, size := int(be.Uint32(src[4:8])), int(int32(be.Uint32(src[8:12])))
		src = src[12:]
		if kind == "prop" {
			if size < 0 || size > len(src) {
				return nil, io.ErrUnexpectedEOF
			}
			if property == "NAME" {
				name = string(src[:size])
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
		out = append(out, Object{Kind: kind, Name: name, Data: data})
		name = ""
	}
	return out, nil
}

// Sprite decodes Allegro RGB565 and removes its magenta mask color.
func Sprite(src []byte) (*image.RGBA, error) {
	if len(src) < 6 || be.Uint16(src) != 16 {
		return nil, fmt.Errorf("expected 16-bit Allegro bitmap")
	}
	width, height := int(be.Uint16(src[2:])), int(be.Uint16(src[4:]))
	if width == 0 || height == 0 || (len(src)-6)/2 != width*height {
		return nil, fmt.Errorf("invalid bitmap dimensions")
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for pixelIndex := 0; pixelIndex < width*height; pixelIndex++ {
		pixel := le.Uint16(src[6+pixelIndex*2:])
		if pixel == 0xf81f {
			continue
		}
		red, green, blue := byte(pixel>>11), byte(pixel>>5&63), byte(pixel&31)
		copy(img.Pix[4*pixelIndex:], []byte{red<<3 | red>>2, green<<2 | green>>4, blue<<3 | blue>>2, 255})
	}
	return img, nil
}

// Sample returns signed little-endian stereo PCM and its original sample rate.
func Sample(src []byte) ([]byte, int, error) {
	if len(src) < 8 {
		return nil, 0, io.ErrUnexpectedEOF
	}
	bits, hz, count := int(be.Uint16(src)), int(be.Uint16(src[2:])), int(be.Uint32(src[4:]))
	src = src[8:]
	if (bits != 8 && bits != 16) || hz == 0 || len(src)/(bits/8) != count {
		return nil, 0, fmt.Errorf("invalid mono Allegro sample")
	}
	dst := make([]byte, count*4)
	for sampleIndex := 0; sampleIndex < count; sampleIndex++ {
		value := uint16(src[sampleIndex]^0x80) << 8
		if bits == 16 {
			value = le.Uint16(src[2*sampleIndex:]) ^ 0x8000
		}
		le.PutUint16(dst[4*sampleIndex:], value)
		le.PutUint16(dst[4*sampleIndex+2:], value)
	}
	return dst, hz, nil
}

// PCX handles the 24-bit, planar RLE images shipped with Rafkill.
func PCX(src []byte) (*image.RGBA, error) {
	if len(src) < 128 || src[0] != 10 || src[2] != 1 || src[3] != 8 || src[65] != 3 {
		return nil, fmt.Errorf("expected 24-bit RLE PCX")
	}
	width := int(le.Uint16(src[8:])) - int(le.Uint16(src[4:])) + 1
	height := int(le.Uint16(src[10:])) - int(le.Uint16(src[6:])) + 1
	stride := int(le.Uint16(src[66:]))
	if width < 1 || height < 1 || width > 2048 || height > 2048 || stride < width || stride > 4096 {
		return nil, fmt.Errorf("invalid PCX dimensions")
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	row := make([]byte, 3*stride)
	src = src[128:]
	for rowIndex := 0; rowIndex < height; rowIndex++ {
		for offset := 0; offset < len(row); {
			if len(src) == 0 {
				return nil, io.ErrUnexpectedEOF
			}
			value := src[0]
			src = src[1:]
			run := 1
			if value&0xc0 == 0xc0 {
				run = int(value & 63)
				if run == 0 || run > len(row)-offset || len(src) == 0 {
					return nil, fmt.Errorf("invalid PCX run")
				}
				value = src[0]
				src = src[1:]
			}
			for range run {
				row[offset] = value
				offset++
			}
		}
		for colIndex := 0; colIndex < width; colIndex++ {
			img.SetRGBA(colIndex, rowIndex, color.RGBA{row[colIndex], row[colIndex+stride], row[colIndex+2*stride], 255})
		}
	}
	return img, nil
}

const Width, Height = 640, 480

// PCK decodes the game's palette-indexed scrolling backgrounds.
func PCK(src []byte, first, last color.RGBA) (*image.RGBA, error) {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	var palette [128][4]byte
	mix := func(start, end byte, shade int) byte { return byte((int(start)*(128-shade) + int(end)*shade) / 128) }
	for shade := range palette {
		palette[shade] = [4]byte{mix(first.R, last.R, shade), mix(first.G, last.G, shade), mix(first.B, last.B, shade), 255}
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
		run, index := 1, int(src[0])-128
		src = src[1:]
		if index < 0 {
			run = index + 128
			if len(src) == 0 {
				return nil, io.ErrUnexpectedEOF
			}
			index = int(src[0])
			src = src[1:]
		}
		if index >= 128 || run > Width*Height-at {
			return nil, fmt.Errorf("invalid PCK run")
		}
		previous = index
		for range run {
			copy(img.Pix[at*4:], palette[index][:])
			at++
		}
	}
	return img, nil
}
