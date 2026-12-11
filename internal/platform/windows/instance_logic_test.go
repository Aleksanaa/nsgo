package windows

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/engine"
)

func TestReadInstanceMessageSingleAndMultiChunk(t *testing.T) {
	// Build a launch payload > 64 KiB using CJK paths, matching the issue #3979 scenario.
	files := make([]string, 0, 1200)
	for i := range 1200 {
		files = append(files, fmt.Sprintf(`C:\用户\文档\项目资料\第%04d份文件_测试长路径名称.txt`, i))
	}
	wantLaunch := engine.Launch{
		Files: files,
		Links: []string{"nsgo://open/中文路径"},
	}
	const wantTask = "Open All"
	payload, err := marshalInstanceLaunch(wantLaunch, wantTask)
	if err != nil {
		t.Fatalf("marshalInstanceLaunch: %v", err)
	}
	if len(payload) <= 64<<10 {
		t.Fatalf("test payload is %d bytes, want > 64 KiB", len(payload))
	}

	for _, chunkSize := range []int{64 << 10, 4096, len(payload)} {
		t.Run(fmt.Sprintf("chunk_%d", chunkSize), func(t *testing.T) {
			offset := 0
			reads := 0
			got, err := readInstanceMessage(engine.MaxLaunchPayload, chunkSize, func(dst []byte) (int, bool, error) {
				reads++
				n := copy(dst, payload[offset:])
				offset += n
				return n, offset < len(payload), nil
			})
			if err != nil {
				t.Fatalf("readInstanceMessage: %v", err)
			}
			if !bytes.Equal(got, payload) {
				t.Fatalf("assembled payload length = %d, want %d", len(got), len(payload))
			}
			if chunkSize < len(payload) && reads < 2 {
				t.Fatalf("reads = %d, want >= 2 for multi-chunk ERROR_MORE_DATA", reads)
			}
			gotLaunch, gotTask, err := engine.UnmarshalLaunchJSON(got)
			if err != nil {
				t.Fatalf("UnmarshalLaunchJSON: %v", err)
			}
			if !slices.Equal(gotLaunch.Files, wantLaunch.Files) || !slices.Equal(gotLaunch.Links, wantLaunch.Links) || gotTask != wantTask {
				t.Fatalf("decoded launch mismatch: files=%d links=%v task=%q", len(gotLaunch.Files), gotLaunch.Links, gotTask)
			}
		})
	}
}

func TestReadInstanceMessageExactCapAndOverCap(t *testing.T) {
	exact := bytes.Repeat([]byte("a"), engine.MaxLaunchPayload)
	offset := 0
	got, err := readInstanceMessage(engine.MaxLaunchPayload, 64<<10, func(dst []byte) (int, bool, error) {
		n := copy(dst, exact[offset:])
		offset += n
		return n, offset < len(exact), nil
	})
	if err != nil {
		t.Fatalf("exact cap read failed: %v", err)
	}
	if len(got) != engine.MaxLaunchPayload {
		t.Fatalf("exact cap len = %d, want %d", len(got), engine.MaxLaunchPayload)
	}

	// Overflow detected immediately when reaching limit with moreData still true.
	offset = 0
	over := bytes.Repeat([]byte("b"), engine.MaxLaunchPayload+1)
	if _, err := readInstanceMessage(engine.MaxLaunchPayload, 64<<10, func(dst []byte) (int, bool, error) {
		n := copy(dst, over[offset:])
		offset += n
		return n, offset < len(over), nil
	}); !errors.Is(err, errInstancePayloadTooLarge) {
		t.Fatalf("over-cap err = %v, want errInstancePayloadTooLarge", err)
	}

	// Overflow detected on final chunk exceeding limit mid-chunk.
	if _, err := readInstanceMessage(100, 64, func(dst []byte) (int, bool, error) {
		return 64, true, nil
	}); !errors.Is(err, errInstancePayloadTooLarge) {
		t.Fatalf("mid-chunk over-cap err = %v, want errInstancePayloadTooLarge", err)
	}
}

func TestReadInstanceMessageErrors(t *testing.T) {
	wantErr := errors.New("broken pipe")
	if _, err := readInstanceMessage(1024, 64, func(dst []byte) (int, bool, error) {
		return 0, false, wantErr
	}); !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}

	if _, err := readInstanceMessage(1024, 64, func(dst []byte) (int, bool, error) {
		return 0, true, nil
	}); err == nil {
		t.Fatal("expected error for zero-byte read with ERROR_MORE_DATA")
	}
}

func TestMarshalInstanceLaunchCap(t *testing.T) {
	huge := engine.Launch{Files: []string{strings.Repeat("x", engine.MaxLaunchPayload)}}
	if _, err := marshalInstanceLaunch(huge, ""); !errors.Is(err, errInstancePayloadTooLarge) {
		t.Fatalf("oversized marshal err = %v, want errInstancePayloadTooLarge", err)
	}
}
