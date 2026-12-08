//go:build !nsgo_noimagedecode

package imagedecode

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/draw"
	"image/png"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	errAPNG = errors.New("imagedecode: invalid APNG")
	pngSig  = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
)

type pngChunk struct {
	typ  string
	data []byte
}

func readPNGChunks(data []byte) ([]pngChunk, bool) {
	if len(data) < len(pngSig) || !bytes.Equal(data[:8], pngSig) {
		return nil, false
	}
	b := data[8:]
	var chunks []pngChunk
	for len(b) >= 12 {
		n := binary.BigEndian.Uint32(b[:4])
		if uint64(n)+12 > uint64(len(b)) {
			break
		}
		typ := string(b[4:8])
		chunks = append(chunks, pngChunk{typ: typ, data: b[8 : 8+n]})
		b = b[12+n:]
		if typ == "IEND" {
			break
		}
	}
	return chunks, len(chunks) > 0
}

func writePNGChunk(buf *bytes.Buffer, typ string, data []byte) {
	var hdr [8]byte
	binary.BigEndian.PutUint32(hdr[:4], uint32(len(data)))
	copy(hdr[4:8], typ)
	buf.Write(hdr[:])
	buf.Write(data)
	h := crc32.NewIEEE()
	_, _ = h.Write(hdr[4:8])
	_, _ = h.Write(data)
	var crc [4]byte
	binary.BigEndian.PutUint32(crc[:], h.Sum32())
	buf.Write(crc[:])
}

type apngFrameSpec struct {
	w, h      int
	x, y      int
	delay     time.Duration
	disposeOp byte
	blendOp   byte
	idats     [][]byte
}

func parseFCTL(d []byte) (apngFrameSpec, error) {
	if len(d) < 26 {
		return apngFrameSpec{}, errAPNG
	}
	w := int(binary.BigEndian.Uint32(d[4:8]))
	h := int(binary.BigEndian.Uint32(d[8:12]))
	x := int(binary.BigEndian.Uint32(d[12:16]))
	y := int(binary.BigEndian.Uint32(d[16:20]))
	num := int(binary.BigEndian.Uint16(d[20:22]))
	den := int(binary.BigEndian.Uint16(d[22:24]))
	if den == 0 {
		den = 100
	}
	delay := time.Duration(num) * time.Second / time.Duration(den)
	return apngFrameSpec{
		w:         w,
		h:         h,
		x:         x,
		y:         y,
		delay:     delay,
		disposeOp: d[24],
		blendOp:   d[25],
	}, nil
}

// decodePNG decodes a standard still PNG or an animated PNG (APNG) composited
// onto its canvas.
func decodePNG(data []byte, straight bool) (*Image, error) {
	chunks, ok := readPNGChunks(data)
	if !ok {
		return decodeStill(data, PNG, straight)
	}
	var ihdr []byte
	var numFrames, numPlays uint32
	hasACTL := false
	for _, c := range chunks {
		switch c.typ {
		case "IHDR":
			if ihdr == nil && len(c.data) >= 13 {
				ihdr = c.data
			}
		case "acTL":
			if len(c.data) >= 8 {
				numFrames = binary.BigEndian.Uint32(c.data[0:4])
				numPlays = binary.BigEndian.Uint32(c.data[4:8])
				hasACTL = true
			}
		case "IDAT":
			// acTL must appear before the first IDAT.
			goto parsedHeader
		}
	}
parsedHeader:
	if !hasACTL || numFrames <= 1 || len(ihdr) < 13 {
		return decodeStill(data, PNG, straight)
	}

	cw := int(binary.BigEndian.Uint32(ihdr[0:4]))
	ch := int(binary.BigEndian.Uint32(ihdr[4:8]))
	if err := checkBitmap(cw, ch); err != nil {
		return nil, err
	}

	var shared []pngChunk
	var frames []apngFrameSpec
	var cur *apngFrameSpec
	seenIDAT := false
	for _, c := range chunks {
		switch c.typ {
		case "PLTE", "tRNS", "gAMA", "cHRM", "sRGB", "iCCP":
			shared = append(shared, c)
		case "fcTL":
			spec, err := parseFCTL(c.data)
			if err != nil {
				return nil, err
			}
			frames = append(frames, spec)
			cur = &frames[len(frames)-1]
		case "IDAT":
			seenIDAT = true
			if cur != nil {
				cur.idats = append(cur.idats, c.data)
			}
		case "fdAT":
			if !seenIDAT || cur == nil || len(c.data) < 4 {
				continue
			}
			cur.idats = append(cur.idats, c.data[4:])
		}
	}
	if len(frames) == 0 {
		return decodeStill(data, PNG, straight)
	}

	keep := min(len(frames), MaxFrames)
	if keep*cw*ch*4 > MaxAnimationBytes {
		keep = 1
	}

	img := &Image{
		Width:  cw,
		Height: ch,
		Plays:  int(numPlays),
		Size:   driver.Size{Width: driver.Points(cw), Height: driver.Points(ch)},
	}
	canvas := image.NewRGBA(image.Rect(0, 0, cw, ch))
	var frameBuf bytes.Buffer
	ihdrCopy := make([]byte, len(ihdr))
	copy(ihdrCopy, ihdr)

	for i, f := range frames[:keep] {
		if f.w <= 0 || f.h <= 0 || len(f.idats) == 0 {
			continue
		}
		if f.w*f.h > MaxPixels {
			return nil, ErrTooLarge
		}
		binary.BigEndian.PutUint32(ihdrCopy[0:4], uint32(f.w))
		binary.BigEndian.PutUint32(ihdrCopy[4:8], uint32(f.h))

		frameBuf.Reset()
		frameBuf.Write(pngSig)
		writePNGChunk(&frameBuf, "IHDR", ihdrCopy)
		for _, sc := range shared {
			writePNGChunk(&frameBuf, sc.typ, sc.data)
		}
		for _, idat := range f.idats {
			writePNGChunk(&frameBuf, "IDAT", idat)
		}
		writePNGChunk(&frameBuf, "IEND", nil)

		m, err := png.Decode(bytes.NewReader(frameBuf.Bytes()))
		if err != nil {
			if i == 0 {
				return nil, err
			}
			break
		}

		var prev []byte
		if f.disposeOp == 2 { // APNG_DISPOSE_OP_PREVIOUS
			prev = bytes.Clone(canvas.Pix)
		}

		b := m.Bounds()
		r := image.Rect(f.x, f.y, f.x+b.Dx(), f.y+b.Dy()).Intersect(canvas.Rect)
		op := draw.Over
		if f.blendOp == 0 { // APNG_BLEND_OP_SOURCE
			op = draw.Src
		}
		draw.Draw(canvas, r, m, b.Min.Add(r.Min.Sub(image.Pt(f.x, f.y))), op)
		img.Frames = append(img.Frames, Frame{Pix: bytes.Clone(canvas.Pix), Delay: frameDelay(f.delay)})

		switch f.disposeOp {
		case 1: // APNG_DISPOSE_OP_BACKGROUND
			draw.Draw(canvas, r, image.Transparent, image.Point{}, draw.Src)
		case 2: // APNG_DISPOSE_OP_PREVIOUS
			copy(canvas.Pix, prev)
		}
	}
	if len(img.Frames) == 0 {
		return nil, fmt.Errorf("%w: an animation without frames", errAPNG)
	}
	if len(img.Frames) == 1 {
		img.Frames[0].Delay = 0
	}
	if straight {
		unpremultiplyFrames(img.Frames)
	}
	return img, nil
}
