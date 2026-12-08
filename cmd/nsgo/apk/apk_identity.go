package apk

import (
	"archive/zip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"unicode/utf16"
)

// APKIdentity is the package name, version metadata, and install channel read
// from an Android APK.
type APKIdentity struct {
	Package     string
	VersionCode int64
	VersionName string
	MinSDK      int
	TargetSDK   int
	Channel     string
}

// ReadAPKIdentity reads AndroidManifest.xml and NSGo's APK Signing Block
// channel entry from an APK.
func ReadAPKIdentity(r io.ReaderAt, size int64) (APKIdentity, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return APKIdentity{}, err
	}
	mf, err := zr.Open("AndroidManifest.xml")
	if err != nil {
		return APKIdentity{}, err
	}
	defer mf.Close()
	const maxManifest = 4 << 20
	data, err := io.ReadAll(io.LimitReader(mf, maxManifest+1))
	if err != nil {
		return APKIdentity{}, err
	}
	if len(data) > maxManifest {
		return APKIdentity{}, fmt.Errorf("AndroidManifest.xml exceeds %d bytes", maxManifest)
	}
	id, err := parseBinaryManifestIdentity(data)
	if err != nil {
		return APKIdentity{}, err
	}
	ch, err := ReadChannel(r, size)
	if err != nil {
		return APKIdentity{}, err
	}
	id.Channel = ch
	return id, nil
}

func parseBinaryManifestIdentity(data []byte) (APKIdentity, error) {
	if len(data) < 8 || binary.LittleEndian.Uint16(data[0:2]) != xmlHeader {
		return APKIdentity{}, errors.New("AndroidManifest.xml is not binary XML")
	}
	totalSize := int(binary.LittleEndian.Uint32(data[4:8]))
	if totalSize > len(data) || totalSize < 8 {
		return APKIdentity{}, errors.New("AndroidManifest.xml has invalid header size")
	}
	hdrSize := int(binary.LittleEndian.Uint16(data[2:4]))
	if hdrSize < 8 || hdrSize > totalSize {
		return APKIdentity{}, errors.New("AndroidManifest.xml has invalid header")
	}

	var stringsPool []string
	var resIDs []uint32
	var id APKIdentity
	foundManifest := false

	for off := hdrSize; off+8 <= totalSize; {
		chunkType := binary.LittleEndian.Uint16(data[off : off+2])
		chunkHdr := int(binary.LittleEndian.Uint16(data[off+2 : off+4]))
		chunkSize := int(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		if chunkSize < 8 || chunkHdr < 8 || chunkHdr > chunkSize || off+chunkSize > totalSize {
			return APKIdentity{}, errors.New("AndroidManifest.xml has malformed chunk")
		}
		chunk := data[off : off+chunkSize]
		switch chunkType {
		case stringPool:
			var err error
			stringsPool, err = parseStringPool(chunk)
			if err != nil {
				return APKIdentity{}, err
			}
		case resourceMap:
			body := chunk[chunkHdr:]
			resIDs = make([]uint32, len(body)/4)
			for i := range resIDs {
				resIDs[i] = binary.LittleEndian.Uint32(body[i*4 : i*4+4])
			}
		case xmlStartElement:
			if chunkHdr+20 > len(chunk) {
				return APKIdentity{}, errors.New("AndroidManifest.xml has truncated element")
			}
			elemNameIdx := binary.LittleEndian.Uint32(chunk[chunkHdr+4 : chunkHdr+8])
			attrStart := int(binary.LittleEndian.Uint16(chunk[chunkHdr+8 : chunkHdr+10]))
			attrSize := int(binary.LittleEndian.Uint16(chunk[chunkHdr+10 : chunkHdr+12]))
			attrCount := int(binary.LittleEndian.Uint16(chunk[chunkHdr+12 : chunkHdr+14]))
			if int(elemNameIdx) >= len(stringsPool) {
				return APKIdentity{}, errors.New("AndroidManifest.xml element name out of bounds")
			}
			elemName := stringsPool[elemNameIdx]
			attrsOff := chunkHdr + attrStart
			if attrSize < 20 || attrsOff+attrSize*attrCount > len(chunk) {
				return APKIdentity{}, errors.New("AndroidManifest.xml has truncated attributes")
			}
			switch elemName {
			case "manifest":
				foundManifest = true
				for i := range attrCount {
					a := chunk[attrsOff+i*attrSize : attrsOff+(i+1)*attrSize]
					nsIdx := int32(binary.LittleEndian.Uint32(a[0:4]))
					nameIdx := binary.LittleEndian.Uint32(a[4:8])
					valKind := a[15]
					valData := binary.LittleEndian.Uint32(a[16:20])
					if int(nameIdx) >= len(stringsPool) {
						continue
					}
					attrName := stringsPool[nameIdx]
					var resID uint32
					if int(nameIdx) < len(resIDs) {
						resID = resIDs[nameIdx]
					}
					switch {
					case nsIdx == -1 && attrName == "package" && valKind == typeString && int(valData) < len(stringsPool):
						id.Package = stringsPool[valData]
					case (resID == 0x0101021b || attrName == "versionCode") && (valKind == typeInt || valKind == typeHex):
						id.VersionCode = int64(int32(valData))
					case (resID == 0x0101021c || attrName == "versionName") && valKind == typeString && int(valData) < len(stringsPool):
						id.VersionName = stringsPool[valData]
					}
				}
			case "uses-sdk":
				for i := range attrCount {
					a := chunk[attrsOff+i*attrSize : attrsOff+(i+1)*attrSize]
					nameIdx := binary.LittleEndian.Uint32(a[4:8])
					valKind := a[15]
					valData := binary.LittleEndian.Uint32(a[16:20])
					if int(nameIdx) >= len(stringsPool) || (valKind != typeInt && valKind != typeHex) {
						continue
					}
					attrName := stringsPool[nameIdx]
					var resID uint32
					if int(nameIdx) < len(resIDs) {
						resID = resIDs[nameIdx]
					}
					switch {
					case resID == 0x0101020c || attrName == "minSdkVersion":
						id.MinSDK = int(int32(valData))
					case resID == 0x01010270 || attrName == "targetSdkVersion":
						id.TargetSDK = int(int32(valData))
					}
				}
			}
		}
		off += chunkSize
	}
	if !foundManifest {
		return APKIdentity{}, errors.New("AndroidManifest.xml has no manifest element")
	}
	if err := validPackage(id.Package); err != nil {
		return APKIdentity{}, err
	}
	if id.VersionCode <= 0 || id.VersionCode > math.MaxInt32 {
		return APKIdentity{}, fmt.Errorf("AndroidManifest.xml has invalid versionCode: %d", id.VersionCode)
	}
	return id, nil
}

func parseStringPool(chunk []byte) ([]string, error) {
	if len(chunk) < 28 {
		return nil, errors.New("AndroidManifest.xml has truncated string pool")
	}
	headerSize := int(binary.LittleEndian.Uint16(chunk[2:4]))
	stringCount := int(binary.LittleEndian.Uint32(chunk[8:12]))
	flags := binary.LittleEndian.Uint32(chunk[16:20])
	stringsStart := int(binary.LittleEndian.Uint32(chunk[20:24]))
	isUTF8 := flags&(1<<8) != 0
	if headerSize < 28 || headerSize+stringCount*4 > len(chunk) || stringsStart > len(chunk) {
		return nil, errors.New("AndroidManifest.xml has invalid string pool offsets")
	}
	out := make([]string, stringCount)
	for i := range stringCount {
		relOff := int(binary.LittleEndian.Uint32(chunk[headerSize+i*4 : headerSize+(i+1)*4]))
		pos := stringsStart + relOff
		if pos < stringsStart || pos >= len(chunk) {
			return nil, errors.New("AndroidManifest.xml string offset out of bounds")
		}
		if isUTF8 {
			_, n1 := decodeUTF8PoolLen(chunk[pos:])
			if n1 == 0 || pos+n1 >= len(chunk) {
				return nil, errors.New("AndroidManifest.xml malformed UTF-8 string")
			}
			byteLen, n2 := decodeUTF8PoolLen(chunk[pos+n1:])
			start := pos + n1 + n2
			if n2 == 0 || start+byteLen > len(chunk) {
				return nil, errors.New("AndroidManifest.xml malformed UTF-8 string length")
			}
			out[i] = string(chunk[start : start+byteLen])
		} else {
			if pos+2 > len(chunk) {
				return nil, errors.New("AndroidManifest.xml malformed UTF-16 string")
			}
			charLen := int(binary.LittleEndian.Uint16(chunk[pos : pos+2]))
			pos += 2
			if charLen&0x8000 != 0 {
				if pos+2 > len(chunk) {
					return nil, errors.New("AndroidManifest.xml malformed extended UTF-16 string")
				}
				charLen = ((charLen & 0x7fff) << 16) | int(binary.LittleEndian.Uint16(chunk[pos:pos+2]))
				pos += 2
			}
			if pos+charLen*2 > len(chunk) {
				return nil, errors.New("AndroidManifest.xml truncated UTF-16 string")
			}
			u16 := make([]uint16, charLen)
			for j := range charLen {
				u16[j] = binary.LittleEndian.Uint16(chunk[pos+j*2 : pos+(j+1)*2])
			}
			out[i] = string(utf16.Decode(u16))
		}
	}
	return out, nil
}

func decodeUTF8PoolLen(b []byte) (int, int) {
	if len(b) == 0 {
		return 0, 0
	}
	v := int(b[0])
	if v&0x80 == 0 {
		return v, 1
	}
	if len(b) < 2 {
		return 0, 0
	}
	return ((v & 0x7f) << 8) | int(b[1]), 2
}
