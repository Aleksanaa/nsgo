//go:build !nsgo_noimagedecode

package imagedecode

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"
)

func buildTestAPNG(t *testing.T) []byte {
	t.Helper()
	encodeSingle := func(c color.RGBA) ([]byte, []byte) {
		im := image.NewRGBA(image.Rect(0, 0, 2, 2))
		for y := range 2 {
			for x := range 2 {
				im.SetRGBA(x, y, c)
			}
		}
		var b bytes.Buffer
		if err := png.Encode(&b, im); err != nil {
			t.Fatalf("png.Encode: %v", err)
		}
		chunks, ok := readPNGChunks(b.Bytes())
		if !ok {
			t.Fatal("failed to read encoded PNG chunks")
		}
		var ihdr, idat []byte
		for _, ch := range chunks {
			switch ch.typ {
			case "IHDR":
				ihdr = ch.data
			case "IDAT":
				idat = append(idat, ch.data...)
			}
		}
		return ihdr, idat
	}
	ihdr, idat0 := encodeSingle(color.RGBA{R: 255, A: 255})
	_, idat1 := encodeSingle(color.RGBA{G: 255, A: 255})

	var buf bytes.Buffer
	buf.Write(pngSig)
	writePNGChunk(&buf, "IHDR", ihdr)

	var actl [8]byte
	binary.BigEndian.PutUint32(actl[0:4], 2) // 2 frames
	binary.BigEndian.PutUint32(actl[4:8], 0) // infinite loop
	writePNGChunk(&buf, "acTL", actl[:])

	makeFCTL := func(seq uint32, delayNum, delayDen uint16) []byte {
		var d [26]byte
		binary.BigEndian.PutUint32(d[0:4], seq)
		binary.BigEndian.PutUint32(d[4:8], 2)
		binary.BigEndian.PutUint32(d[8:12], 2)
		binary.BigEndian.PutUint16(d[20:22], delayNum)
		binary.BigEndian.PutUint16(d[22:24], delayDen)
		return d[:]
	}
	writePNGChunk(&buf, "fcTL", makeFCTL(0, 1, 10)) // 100ms
	writePNGChunk(&buf, "IDAT", idat0)
	writePNGChunk(&buf, "fcTL", makeFCTL(1, 2, 10)) // 200ms
	fdat := make([]byte, 4+len(idat1))
	binary.BigEndian.PutUint32(fdat[0:4], 2)
	copy(fdat[4:], idat1)
	writePNGChunk(&buf, "fdAT", fdat)
	writePNGChunk(&buf, "IEND", nil)
	return buf.Bytes()
}

func TestDecodeAPNG(t *testing.T) {
	raw := buildTestAPNG(t)
	img, err := Decode(raw, Options{Layout: RGBA})
	if err != nil {
		t.Fatalf("Decode APNG: %v", err)
	}
	if img.Width != 2 || img.Height != 2 {
		t.Fatalf("size = %dx%d, want 2x2", img.Width, img.Height)
	}
	if len(img.Frames) != 2 {
		t.Fatalf("frames = %d, want 2", len(img.Frames))
	}
	if img.Frames[0].Delay != 100*time.Millisecond || img.Frames[1].Delay != 200*time.Millisecond {
		t.Fatalf("delays = (%v, %v), want (100ms, 200ms)", img.Frames[0].Delay, img.Frames[1].Delay)
	}
	if got := img.Frames[0].Pix[:4]; !bytes.Equal(got, []byte{255, 0, 0, 255}) {
		t.Fatalf("frame 0 pixel = %v, want red", got)
	}
	if got := img.Frames[1].Pix[:4]; !bytes.Equal(got, []byte{0, 255, 0, 255}) {
		t.Fatalf("frame 1 pixel = %v, want green", got)
	}
}
