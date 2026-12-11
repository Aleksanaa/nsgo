//go:build !nsgo_noimagedecode

package imagedecode

import (
	"bytes"
	"encoding/binary"
	"math"
)

// Plays returns how many times an animated GIF, WebP or APNG plays, 0
// for ever, read from its header without decoding it, for a decoder that
// does not report it: as Decode reports it in Image.Plays.
func Plays(data []byte) int {
	switch Sniff(data) {
	case GIF:
		// The NETSCAPE2.0 application extension's loop count, its
		// sub-block 1, counts repetitions after the first play.
		for _, app := range []string{"NETSCAPE2.0", "ANIMEXTS1.0"} {
			i := bytes.Index(data, []byte("\x21\xff\x0b"+app))
			if i < 0 {
				continue
			}
			b := data[i+3+len(app):]
			if len(b) >= 4 && b[0] >= 3 && b[1] == 1 {
				return gifPlays(int(binary.LittleEndian.Uint16(b[2:])))
			}
		}
		return gifPlays(-1)
	case WebP:
		if len(data) < 12 {
			return 0
		}
		for _, c := range riffChunks(data[12:]) {
			if c.id == "ANIM" && len(c.data) >= 6 {
				return int(binary.LittleEndian.Uint16(c.data[4:]))
			}
		}
	case PNG:
		chunks, _ := readPNGChunks(data)
		for _, c := range chunks {
			if c.typ == "acTL" && len(c.data) >= 8 {
				return int(min(uint64(binary.BigEndian.Uint32(c.data[4:8])), uint64(math.MaxInt32)))
			}
			if c.typ == "IDAT" {
				break
			}
		}
	}
	return 0
}
