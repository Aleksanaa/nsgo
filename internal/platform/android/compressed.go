package android

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image/png"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// compressedEnvelopeMagic tags a msgCanvasImage payload carrying raw GPU
// block-compressed level-0 bytes so Android's CompressedCanvasBlitter uploads
// it directly to OpenGL ES 3.0 without allocating a full RGBA Bitmap.
var compressedEnvelopeMagic = [4]byte{'N', 'S', 'G', 'C'}

const compressedEnvelopeHeaderSize = 14

// encodeCompressedCanvasPayload packs c's level 0 into the NSGC wire envelope.
func encodeCompressedCanvasPayload(c *driver.CompressedImage) ([]byte, error) {
	if c == nil || !c.Format.Valid() {
		return nil, errors.New("android: invalid compressed image")
	}
	w, h, bpr, raw, ok := c.BaseLevel()
	if !ok {
		return nil, errors.New("android: compressed image missing level 0")
	}
	packed, err := driver.PackCompressedBlocks(driver.CompressedGPUFormat(c.Format), w, h, driver.GPUDataLayout{BytesPerRow: bpr}, raw)
	if err != nil {
		return nil, err
	}
	out := make([]byte, compressedEnvelopeHeaderSize+len(packed))
	copy(out[0:4], compressedEnvelopeMagic[:])
	out[4] = byte(driver.CompressedGPUFormat(c.Format))
	if c.Premultiplied {
		out[5] = 1
	}
	binary.BigEndian.PutUint32(out[6:10], w)
	binary.BigEndian.PutUint32(out[10:14], h)
	copy(out[14:], packed)
	return out, nil
}

// decodeCompressedToPNG decodes c's level 0 on the CPU into a fast uncompressed PNG
// for image views, unsupported compressed formats (e.g. BCn on Android), and older
// runtimes built before CAP_COMPRESSED_ETC2 / CAP_COMPRESSED_ASTC.
func decodeCompressedToPNG(c *driver.CompressedImage) ([]byte, error) {
	rgba, err := driver.DecodeCompressedImageToRGBA(c)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.NoCompression}
	if err := enc.Encode(&b, rgba); err != nil {
		return nil, fmt.Errorf("android: encode compressed fallback PNG: %w", err)
	}
	return b.Bytes(), nil
}

// supportsCompressedCanvasFormat reports whether a runtime advertising etc2 and
// astc capabilities can upload and draw format natively on OpenGL ES 3.0 without
// CPU RGBA expansion.
func supportsCompressedCanvasFormat(format driver.CompressedFormat, etc2, astc bool) bool {
	switch format {
	case driver.CompressedETC2RGB8Unorm, driver.CompressedETC2RGB8UnormSRGB,
		driver.CompressedETC2RGBA8Unorm, driver.CompressedETC2RGBA8UnormSRGB:
		return etc2
	case driver.CompressedASTC4x4Unorm, driver.CompressedASTC4x4UnormSRGB:
		return astc
	default:
		return false
	}
}
