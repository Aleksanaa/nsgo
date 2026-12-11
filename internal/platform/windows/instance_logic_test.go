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

func TestInstancePipeSDDLAndDACLValidation(t *testing.T) {
	const userSID = "S-1-5-21-3623811015-3361044348-30300820-1013"
	const otherSID = "S-1-5-21-3623811015-3361044348-30300820-1014"

	sddl, err := instancePipeSDDL(userSID)
	if err != nil {
		t.Fatalf("instancePipeSDDL(%q): %v", userSID, err)
	}
	if sddl != "D:P(A;;GA;;;"+userSID+")" {
		t.Fatalf("instancePipeSDDL = %q", sddl)
	}
	if err := verifyOwnerOnlyDACL(sddl, userSID); err != nil {
		t.Fatalf("verifyOwnerOnlyDACL(%q): %v", sddl, err)
	}

	// Windows maps GA to FA / 0x1f01ff on named pipes when reading back.
	for _, okSDDL := range []string{
		"D:P(A;;FA;;;" + userSID + ")",
		"D:P(A;;0x1f01ff;;;" + userSID + ")",
		"D:(A;;FRFW;;;" + userSID + ")",
	} {
		if err := verifyOwnerOnlyDACL(okSDDL, userSID); err != nil {
			t.Errorf("verifyOwnerOnlyDACL(%q) = %v, want nil", okSDDL, err)
		}
	}

	for _, badSID := range []string{"", "WD", "S-1-5-", "S-1-5-21-1)(A;;GA;;;WD"} {
		if _, err := instancePipeSDDL(badSID); err == nil {
			t.Errorf("instancePipeSDDL(%q) succeeded, want error", badSID)
		}
	}

	for _, badSDDL := range []string{
		"",
		"D:",
		"D:P",
		"D:P(A;;GA;;;WD)",
		"D:P(A;;GA;;;" + userSID + ")(A;;GW;;;WD)",
		"D:P(A;;GA;;;" + userSID + ")(A;;GW;;;AU)",
		"D:P(A;;GA;;;" + userSID + ")(A;;GA;;;" + otherSID + ")",
		"D:P(D;;GA;;;" + userSID + ")",
		"D:P(A;;;;;" + userSID + ")",
	} {
		if err := verifyOwnerOnlyDACL(badSDDL, userSID); err == nil {
			t.Errorf("verifyOwnerOnlyDACL(%q) = nil, want error", badSDDL)
		}
	}
}

func TestVerifyInstancePeerIdentityAndDelivery(t *testing.T) {
	const userA = "S-1-5-21-100-200-300-1001"
	const userB = "S-1-5-21-100-200-300-1002"
	self := instancePeerIdentity{session: 1, userSID: userA}
	payload := []byte(`{"links":["myapp://oauth/callback?code=secret"]}`)

	// Matching session and user SID delivers payload and allows foreground.
	var fgPID uint32
	var wrote []byte
	err := deliverInstanceLaunch(
		payload,
		func() (uint32, error) {
			return 4242, verifyInstancePeerIdentity(self, instancePeerIdentity{session: 1, userSID: userA})
		},
		func(pid uint32) { fgPID = pid },
		func(data []byte) error { wrote = append([]byte(nil), data...); return nil },
	)
	if err != nil {
		t.Fatalf("matching peer delivery failed: %v", err)
	}
	if fgPID != 4242 || !bytes.Equal(wrote, payload) {
		t.Fatalf("matching delivery fgPID=%d wrote=%q, want 4242 and %q", fgPID, wrote, payload)
	}

	// Mismatched session or mismatched user SID must reject before AllowSetForegroundWindow or WriteFile.
	for name, server := range map[string]instancePeerIdentity{
		"other_session": {session: 2, userSID: userA},
		"other_user":    {session: 1, userSID: userB},
		"empty_user":    {session: 1, userSID: ""},
	} {
		t.Run(name, func(t *testing.T) {
			fgCalled := false
			writeCalled := false
			err := deliverInstanceLaunch(
				payload,
				func() (uint32, error) {
					return 9999, verifyInstancePeerIdentity(self, server)
				},
				func(uint32) { fgCalled = true },
				func([]byte) error { writeCalled = true; return nil },
			)
			if !errors.Is(err, errInstancePeerUntrusted) {
				t.Fatalf("err = %v, want errInstancePeerUntrusted", err)
			}
			if fgCalled {
				t.Fatal("allowForeground was called for an untrusted server")
			}
			if writeCalled {
				t.Fatal("write was called for an untrusted server")
			}
		})
	}
}
