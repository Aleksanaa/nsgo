//go:build !nsgo_noimagedecode

package imagedecode

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"time"

	"golang.org/x/image/webp"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var errWebP = errors.New("imagedecode: invalid WebP")

// riffChunk is a chunk of a RIFF container.
type riffChunk struct {
	id   string
	data []byte
}

// riffChunks reads the chunks in b, stopping at a truncated one.
func riffChunks(b []byte) []riffChunk {
	var chunks []riffChunk
	for len(b) >= 8 {
		n := binary.LittleEndian.Uint32(b[4:])
		if uint64(n) > uint64(len(b)-8) {
			break
		}
		end := 8 + int(n)
		chunks = append(chunks, riffChunk{string(b[:4]), b[8:end]})
		b = b[end:]
		if n&1 == 1 && len(b) > 0 {
			b = b[1:]
		}
	}
	return chunks
}

// riff writes chunks as a WebP file.
func riff(chunks ...riffChunk) []byte {
	var body bytes.Buffer
	body.WriteString("WEBP")
	for _, c := range chunks {
		body.WriteString(c.id)
		_ = binary.Write(&body, binary.LittleEndian, uint32(len(c.data)))
		body.Write(c.data)
		if len(c.data)&1 == 1 {
			body.WriteByte(0)
		}
	}
	out := make([]byte, 8, 8+body.Len())
	copy(out, "RIFF")
	binary.LittleEndian.PutUint32(out[4:], uint32(body.Len()))
	return append(out, body.Bytes()...)
}

func le24(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 }

// WebPAnimation holds a canvas and its encoded ANMF chunks within the decode limits.
type WebPAnimation struct {
	Width, Height int
	Plays         int
	Frames        [][]byte
}

// WebPFrame holds a validated static WebP picture and its animation placement.
type WebPFrame struct {
	Data           []byte
	Rect           image.Rectangle
	Delay          time.Duration
	Blend, Dispose bool
}

// ParseWebPAnimation reads an animation's canvas and bounded frame list.
// A static WebP returns nil. Frames borrow data.
func ParseWebPAnimation(data []byte, stillOnly bool) (*WebPAnimation, error) {
	if Sniff(data) != WebP {
		return nil, ErrFormat
	}
	end := min(uint64(len(data)), uint64(binary.LittleEndian.Uint32(data[4:]))+8)
	if end < 12 {
		return nil, errWebP
	}
	chunks := riffChunks(data[12:end])
	if len(chunks) == 0 || chunks[0].id != "VP8X" || len(chunks[0].data) < 10 || chunks[0].data[0]&0x02 == 0 {
		return nil, nil
	}
	header := chunks[0].data
	w, h := 1+le24(header[4:]), 1+le24(header[7:])
	if err := checkBitmap(w, h); err != nil {
		return nil, err
	}
	if !stillOnly && int64(w)*int64(h) > MaxPixels {
		return nil, ErrTooLarge
	}
	animation := &WebPAnimation{Width: w, Height: h}
	limit := MaxFrames
	if stillOnly {
		limit = 1
	}
	for _, chunk := range chunks[1:] {
		switch chunk.id {
		case "ANIM":
			if !stillOnly && len(chunk.data) >= 6 {
				animation.Plays = int(binary.LittleEndian.Uint16(chunk.data[4:]))
			}
		case "ANMF":
			animation.Frames = append(animation.Frames, chunk.data)
			if len(animation.Frames) == limit {
				return animation, nil
			}
		}
	}
	if len(animation.Frames) == 0 {
		return nil, fmt.Errorf("%w: an animation without frames", errWebP)
	}
	return animation, nil
}

// decodeWebP decodes a still WebP with x/image/webp, or the frames of an
// animated one composited on its canvas (or only frame 0 when stillOnly is set).
// x/image/webp reads still images only, so each frame of an animation becomes
// a still WebP of its own.
func decodeWebP(data []byte, straight, stillOnly bool) (*Image, error) {
	animation, err := ParseWebPAnimation(data, stillOnly)
	if err != nil {
		return nil, err
	}
	if animation == nil {
		end := len(data)
		if size := uint64(binary.LittleEndian.Uint32(data[4:])) + 8; size < uint64(end) {
			end = int(max(size, 12))
		}
		chunks := riffChunks(data[12:end])
		if len(chunks) > 0 && chunks[0].id == "VP8X" && len(chunks[0].data) >= 10 {
			vp8x := chunks[0].data
			cw, ch := 1+le24(vp8x[4:]), 1+le24(vp8x[7:])
			if err := checkBitmap(cw, ch); err != nil {
				return nil, err
			}
		}
		cfg, err := webp.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		if err := checkBitmap(cfg.Width, cfg.Height); err != nil {
			return nil, err
		}
		m, err := webp.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		return still(m, straight), nil
	}
	cw, ch := animation.Width, animation.Height
	img := &Image{Size: driver.Size{Width: driver.Points(cw), Height: driver.Points(ch)}, Plays: animation.Plays}
	frames := animation.Frames
	keep := len(frames)
	outW, outH := AnimationOutputSize(cw, ch, keep)
	img.Width, img.Height = outW, outH
	canvas := image.NewRGBA(image.Rect(0, 0, cw, ch))
	var dispose image.Rectangle
	for i, f := range frames[:keep] {
		frame, err := ParseWebPFrame(f)
		var m image.Image
		if err == nil {
			m, err = webp.Decode(bytes.NewReader(frame.Data))
		}
		if err != nil {
			if i == 0 {
				return nil, err
			}
			break // A damaged frame ends the animation after the frames decoded.
		}
		draw.Draw(canvas, dispose, image.Transparent, image.Point{}, draw.Src)
		b := m.Bounds()
		r := frame.Rect.Intersect(canvas.Rect)
		op := draw.Over
		if !frame.Blend {
			op = draw.Src
		}
		draw.Draw(canvas, r, m, b.Min.Add(r.Min.Sub(frame.Rect.Min)), op)
		img.Frames = append(img.Frames, Frame{Pix: snapshotFrame(canvas, outW, outH), Delay: FrameDelay(frame.Delay)})
		dispose = image.Rectangle{}
		if frame.Dispose {
			dispose = r
		}
	}
	if len(img.Frames) == 0 {
		return nil, fmt.Errorf("%w: an animation without frames", errWebP)
	}
	if len(img.Frames) == 1 {
		img.Frames[0].Delay = 0
	}
	if straight {
		unpremultiplyFrames(img.Frames)
	}
	return img, nil
}

// ParseWebPFrame validates an ANMF chunk and wraps its compressed picture
// as a static WebP for the platform's decoder.
func ParseWebPFrame(f []byte) (WebPFrame, error) {
	if len(f) < 16 {
		return WebPFrame{}, errWebP
	}
	x, y := 2*le24(f), 2*le24(f[3:])
	w, h := 1+le24(f[6:]), 1+le24(f[9:])
	delay := time.Duration(le24(f[12:])) * time.Millisecond
	flags := f[15]
	if int64(w)*int64(h) > MaxPixels {
		return WebPFrame{}, ErrTooLarge
	}
	var alph, vp8, vp8l []byte
	for _, c := range riffChunks(f[16:]) {
		switch c.id {
		case "ALPH":
			alph = c.data
		case "VP8 ":
			vp8 = c.data
		case "VP8L":
			vp8l = c.data
		}
	}
	var file []byte
	switch {
	case vp8l != nil:
		file = riff(riffChunk{"VP8L", vp8l})
	case vp8 != nil && alph != nil:
		header := make([]byte, 10)
		header[0] = 0x10 // alpha
		header[4], header[5], header[6] = byte(w-1), byte((w-1)>>8), byte((w-1)>>16)
		header[7], header[8], header[9] = byte(h-1), byte((h-1)>>8), byte((h-1)>>16)
		file = riff(riffChunk{"VP8X", header}, riffChunk{"ALPH", alph}, riffChunk{"VP8 ", vp8})
	case vp8 != nil:
		file = riff(riffChunk{"VP8 ", vp8})
	default:
		return WebPFrame{}, fmt.Errorf("%w: a frame without a picture", errWebP)
	}
	cfg, err := webp.DecodeConfig(bytes.NewReader(file))
	if err != nil {
		return WebPFrame{}, err
	}
	if cfg.Width != w || cfg.Height != h {
		return WebPFrame{}, fmt.Errorf("%w: a %d×%d frame holds a %d×%d picture", errWebP, w, h, cfg.Width, cfg.Height)
	}
	return WebPFrame{Data: file, Rect: image.Rect(x, y, x+w, y+h),
		Delay: delay, Blend: flags&0x02 == 0, Dispose: flags&0x01 != 0}, nil
}
