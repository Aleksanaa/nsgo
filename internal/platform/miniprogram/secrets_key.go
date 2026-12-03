package miniprogram

import (
	"cmp"
	"encoding/binary"
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// secretStoragePrefix keeps secrets disjoint from plain storage's "nsgo:<id>:"
// keys so Storage.Load and Storage.Clear never read or delete them.
const secretStoragePrefix = "nsgo-secret:"

// secretStorageKey names (service, account) in encrypted mini program storage
// without collisions across delimiters or length boundaries.
func secretStorageKey(service, account string) string {
	buf := make([]byte, 4+len(service)+len(account))
	binary.BigEndian.PutUint32(buf[:4], uint32(len(service)))
	copy(buf[4:], service)
	copy(buf[4+len(service):], account)
	sum := driver.Sum256(buf)
	return secretStoragePrefix + hex.EncodeToString(sum[:])
}

// isStorageNotFound reports whether a mini program storage failure means no
// entry exists for the key (e.g. WeChat's "getStorage:fail data not found").
func isStorageNotFound(errMsg string) bool {
	return strings.Contains(strings.ToLower(errMsg), "data not found")
}

// encryptedStorageSince is the base library version each platform's setStorage and getStorage take encrypt from, by the platform's name in a mini game's config (nsgoMP.platform).
var encryptedStorageSince = map[string]string{"wechat": "2.21.3"}

// compareBaseLibrary compares two base library versions, dot-separated numbers such as 2.21.3, as -1, 0 or 1; a part that is not a number counts as 0, and missing parts as 0.
func compareBaseLibrary(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(as), len(bs)) {
		var x, y int
		if i < len(as) {
			x, _ = strconv.Atoi(strings.TrimSpace(as[i]))
		}
		if i < len(bs) {
			y, _ = strconv.Atoi(strings.TrimSpace(bs[i]))
		}
		if c := cmp.Compare(x, y); c != 0 {
			return c
		}
	}
	return 0
}
