package svgdecode

import (
	"bytes"
	"encoding/binary"
	"errors"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var errUnsupportedSize = errors.New("imagedecode: unknown image format")

// ImageSize reads the intrinsic size of PNG, JPEG, GIF, WebP or SVG bytes
// directly from their headers, without importing Go's pixel decoders.
func ImageSize(data []byte) (driver.Size, error) {
	if len(data) == 0 {
		return driver.Size{}, errUnsupportedSize
	}
	switch {
	case len(data) >= 24 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) && string(data[12:16]) == "IHDR":
		w := binary.BigEndian.Uint32(data[16:20])
		h := binary.BigEndian.Uint32(data[20:24])
		if w == 0 || h == 0 {
			return driver.Size{}, errors.New("imagedecode: image has no pixels")
		}
		return driver.Size{Width: driver.Points(w), Height: driver.Points(h)}, nil
	case len(data) >= 10 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a"):
		w := binary.LittleEndian.Uint16(data[6:8])
		h := binary.LittleEndian.Uint16(data[8:10])
		if w == 0 || h == 0 {
			return driver.Size{}, errors.New("imagedecode: image has no pixels")
		}
		return driver.Size{Width: driver.Points(w), Height: driver.Points(h)}, nil
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return webpHeaderSize(data)
	case len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff:
		return jpegHeaderSize(data)
	case Sniff(data):
		return Size(data)
	}
	return driver.Size{}, errUnsupportedSize
}

func jpegHeaderSize(data []byte) (driver.Size, error) {
	i := 2
	for i+4 <= len(data) {
		for i < len(data) && data[i] != 0xff {
			i++
		}
		for i < len(data) && data[i] == 0xff {
			i++
		}
		if i >= len(data) {
			break
		}
		marker := data[i]
		i++
		if marker == 0xd9 || marker == 0xda { // EOI / SOS
			break
		}
		if marker == 0x01 || (marker >= 0xd0 && marker <= 0xd8) {
			continue
		}
		if i+2 > len(data) {
			break
		}
		segLen := int(binary.BigEndian.Uint16(data[i : i+2]))
		if segLen < 2 || i+segLen > len(data) {
			break
		}
		switch marker {
		case 0xc0, 0xc1, 0xc2, 0xc3, 0xc5, 0xc6, 0xc7, 0xc9, 0xca, 0xcb, 0xcd, 0xce, 0xcf:
			if segLen >= 7 {
				h := binary.BigEndian.Uint16(data[i+3 : i+5])
				w := binary.BigEndian.Uint16(data[i+5 : i+7])
				if w == 0 || h == 0 {
					return driver.Size{}, errors.New("imagedecode: image has no pixels")
				}
				return driver.Size{Width: driver.Points(w), Height: driver.Points(h)}, nil
			}
		}
		i += segLen
	}
	return driver.Size{}, errUnsupportedSize
}

func webpHeaderSize(data []byte) (driver.Size, error) {
	if len(data) < 20 {
		return driver.Size{}, errUnsupportedSize
	}
	chunk := string(data[12:16])
	switch chunk {
	case "VP8X":
		if len(data) < 30 {
			return driver.Size{}, errUnsupportedSize
		}
		w := 1 + uint32(data[24]) | uint32(data[25])<<8 | uint32(data[26])<<16
		h := 1 + uint32(data[27]) | uint32(data[28])<<8 | uint32(data[29])<<16
		return driver.Size{Width: driver.Points(w), Height: driver.Points(h)}, nil
	case "VP8 ":
		if len(data) < 30 || data[23] != 0x9d || data[24] != 0x01 || data[25] != 0x2a {
			return driver.Size{}, errUnsupportedSize
		}
		w := binary.LittleEndian.Uint16(data[26:28]) & 0x3fff
		h := binary.LittleEndian.Uint16(data[28:30]) & 0x3fff
		if w == 0 || h == 0 {
			return driver.Size{}, errors.New("imagedecode: image has no pixels")
		}
		return driver.Size{Width: driver.Points(w), Height: driver.Points(h)}, nil
	case "VP8L":
		if len(data) < 25 || data[20] != 0x2f {
			return driver.Size{}, errUnsupportedSize
		}
		bits := binary.LittleEndian.Uint32(data[21:25])
		w := (bits & 0x3fff) + 1
		h := ((bits >> 14) & 0x3fff) + 1
		return driver.Size{Width: driver.Points(w), Height: driver.Points(h)}, nil
	}
	return driver.Size{}, errUnsupportedSize
}
