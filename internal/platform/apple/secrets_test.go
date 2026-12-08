//go:build darwin

package apple

import (
	"encoding/binary"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestKeychainKeepsReadsAndDeletes writes, reads, replaces and deletes a generic password of the machine's keychain. It touches the user's keychain, so it runs only when NSGO_TEST_KEYCHAIN is set, in a session whose login keychain is unlocked.
func TestKeychainKeepsReadsAndDeletes(t *testing.T) {
	if os.Getenv("NSGO_TEST_KEYCHAIN") == "" {
		t.Skip("set NSGO_TEST_KEYCHAIN to write a test item to this machine's keychain")
	}
	var k Keychain
	item := driver.SecretItem{Service: "dev.nsgo.test.secrets", Account: "keychain-test"}
	t.Cleanup(func() { k.DeleteSecret(item) })
	if err := k.DeleteSecret(item); err != nil {
		t.Fatalf("deleting what is not there: %v", err)
	}
	if v, ok, err := k.ReadSecret(item); ok || err != nil {
		t.Fatalf("before writing: %q %v %v", v, ok, err)
	}
	for _, value := range []string{"first", "second\x00with a zero byte"} {
		if err := k.WriteSecret(item, value); err != nil {
			t.Fatal(err)
		}
		if v, ok, err := k.ReadSecret(item); v != value || !ok || err != nil {
			t.Fatalf("after writing %q: %q %v %v", value, v, ok, err)
		}
	}
	if err := k.DeleteSecret(item); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := k.ReadSecret(item); ok || err != nil {
		t.Fatalf("after deleting: %v %v", ok, err)
	}
}

func TestParseEntitlementsPlistAndSuperBlob(t *testing.T) {
	const plist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>application-identifier</key>
	<string>LXCL4Z68GU.ai.yldm.kando.mobile</string>
	<key>com.apple.developer.team-identifier</key>
	<string>LXCL4Z68GU</string>
	<key>keychain-access-groups</key>
	<array>
		<string>LXCL4Z68GU.ai.yldm.kando.mobile</string>
		<string>LXCL4Z68GU.*</string>
	</array>
	<key>nested</key>
	<dict>
		<key>application-identifier</key>
		<string>WRONG.nested.id</string>
	</dict>
</dict>
</plist>`

	ents := parseEntitlementsPlist([]byte(plist))
	if ents.appID != "LXCL4Z68GU.ai.yldm.kando.mobile" {
		t.Fatalf("appID = %q", ents.appID)
	}
	if ents.teamID != "LXCL4Z68GU" {
		t.Fatalf("teamID = %q", ents.teamID)
	}
	if want := []string{"LXCL4Z68GU.ai.yldm.kando.mobile", "LXCL4Z68GU.*"}; !slices.Equal(ents.keychainAccessGroups, want) {
		t.Fatalf("keychainAccessGroups = %v, want %v", ents.keychainAccessGroups, want)
	}

	// Wrap the plist in a synthetic CS_SuperBlob with a dummy slot 0 and slot 5.
	dummyBlob := make([]byte, 16)
	binary.BigEndian.PutUint32(dummyBlob[0:4], 0xfade0c02)
	binary.BigEndian.PutUint32(dummyBlob[4:8], uint32(len(dummyBlob)))

	entBlob := make([]byte, 8+len(plist))
	binary.BigEndian.PutUint32(entBlob[0:4], csMagicEmbeddedEntitlements)
	binary.BigEndian.PutUint32(entBlob[4:8], uint32(len(entBlob)))
	copy(entBlob[8:], plist)

	headerLen := 12 + 2*8
	super := make([]byte, headerLen+len(dummyBlob)+len(entBlob))
	binary.BigEndian.PutUint32(super[0:4], csMagicEmbeddedSignature)
	binary.BigEndian.PutUint32(super[4:8], uint32(len(super)))
	binary.BigEndian.PutUint32(super[8:12], 2)
	binary.BigEndian.PutUint32(super[12:16], 0)
	binary.BigEndian.PutUint32(super[16:20], uint32(headerLen))
	binary.BigEndian.PutUint32(super[20:24], csSlotEntitlements)
	binary.BigEndian.PutUint32(super[24:28], uint32(headerLen+len(dummyBlob)))
	copy(super[headerLen:], dummyBlob)
	copy(super[headerLen+len(dummyBlob):], entBlob)

	gotXML := extractCodeSignatureEntitlements(super)
	if string(gotXML) != plist {
		t.Fatalf("extracted XML mismatch: %q", string(gotXML))
	}
	if extractCodeSignatureEntitlements([]byte("bad")) != nil {
		t.Fatal("expected nil for invalid superblob")
	}
}

func TestReadMachOEntitlementsFromSignedExecutable(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "signed-fixture")
	if err := os.WriteFile(bin, data, 0o755); err != nil {
		t.Fatal(err)
	}
	entsPath := filepath.Join(dir, "ents.plist")
	const entsPlist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>application-identifier</key>
	<string>LXCL4Z68GU.ai.yldm.kando.mobile</string>
	<key>keychain-access-groups</key>
	<array>
		<string>LXCL4Z68GU.ai.yldm.kando.mobile</string>
	</array>
</dict>
</plist>`
	if err := os.WriteFile(entsPath, []byte(entsPlist), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("codesign", "--force", "--sign", "-", "--entitlements", entsPath, bin).CombinedOutput(); err != nil {
		t.Skipf("codesign unavailable: %v (%s)", err, out)
	}
	got := readMachOEntitlements(bin)
	if got.appID != "LXCL4Z68GU.ai.yldm.kando.mobile" {
		t.Fatalf("appID = %q, want LXCL4Z68GU.ai.yldm.kando.mobile", got.appID)
	}
	if got.teamID != "LXCL4Z68GU" {
		t.Fatalf("teamID = %q, want LXCL4Z68GU", got.teamID)
	}
	if !slices.Equal(got.keychainAccessGroups, []string{"LXCL4Z68GU.ai.yldm.kando.mobile"}) {
		t.Fatalf("keychainAccessGroups = %v", got.keychainAccessGroups)
	}
}

func TestDefaultAndLegacyGroups(t *testing.T) {
	// macOS stays on the login keychain by default (no access group, no migration).
	if def, leg := defaultAndLegacyGroups(true, processEntitlements{appID: "LXCL4Z68GU.ai.yldm.kando"}); def != "" || len(leg) != 0 {
		t.Fatalf("macOS: got def=%q leg=%v", def, leg)
	}
	// iOS device build uses explicit application-identifier and checks the team wildcard.
	def, leg := defaultAndLegacyGroups(false, processEntitlements{
		appID:                "LXCL4Z68GU.ai.yldm.kando.mobile",
		teamID:               "LXCL4Z68GU",
		keychainAccessGroups: []string{"LXCL4Z68GU.ai.yldm.kando.mobile", "LXCL4Z68GU.*"},
	})
	if def != "LXCL4Z68GU.ai.yldm.kando.mobile" || !slices.Equal(leg, []string{"LXCL4Z68GU.*"}) {
		t.Fatalf("iOS device: got def=%q leg=%v", def, leg)
	}
	// iOS simulator has no team prefix and must not synthesize a bogus "dev.*" wildcard.
	def, leg = defaultAndLegacyGroups(false, processEntitlements{appID: "dev.example.app"})
	if def != "dev.example.app" || len(leg) != 0 {
		t.Fatalf("iOS simulator: got def=%q leg=%v", def, leg)
	}
}

type fakeKeychainKey struct {
	service, account, group string
	dataProtection          bool
}

type fakeKeychainOps struct {
	allowedGroups map[string]bool
	items         map[fakeKeychainKey]keychainRecord
	locked        map[fakeKeychainKey]bool
	listCalls     map[string]int
}

func newFakeKeychainOps(allowed ...string) *fakeKeychainOps {
	m := make(map[string]bool, len(allowed))
	for _, g := range allowed {
		m[g] = true
	}
	return &fakeKeychainOps{
		allowedGroups: m,
		items:         map[fakeKeychainKey]keychainRecord{},
		locked:        map[fakeKeychainKey]bool{},
		listCalls:     map[string]int{},
	}
}

func (f *fakeKeychainOps) checkGroup(group string) bool {
	if group == "" || len(f.allowedGroups) == 0 {
		return true
	}
	return f.allowedGroups[group]
}

func (f *fakeKeychainOps) read(service, account, group string, dp bool) (string, bool, int32, error) {
	rec, ok, status, err := f.readRecord(service, account, group, dp)
	return rec.value, ok, status, err
}

func (f *fakeKeychainOps) readRecord(service, account, group string, dp bool) (keychainRecord, bool, int32, error) {
	if !f.checkGroup(group) {
		return keychainRecord{}, false, errSecMissingEntitlement, os.ErrPermission
	}
	k := fakeKeychainKey{service, account, group, dp}
	if f.locked[k] {
		return keychainRecord{}, false, errSecInteractionNotAllowed, os.ErrPermission
	}
	rec, ok := f.items[k]
	if !ok {
		return keychainRecord{}, false, errSecItemNotFound, nil
	}
	return rec, true, 0, nil
}

func (f *fakeKeychainOps) write(service, account, group, label, value string, accessible driver.SecretAccessible, rawAccessible string, dp, addOnly bool) (int32, error) {
	if !f.checkGroup(group) {
		return errSecMissingEntitlement, os.ErrPermission
	}
	k := fakeKeychainKey{service, account, group, dp}
	if addOnly {
		if _, exists := f.items[k]; exists {
			return errSecDuplicateItem, nil
		}
	}
	acc := rawAccessible
	if acc == "" && accessible != driver.SecretAccessibleDefault {
		acc = string(rune('0' + accessible))
	}
	f.items[k] = keychainRecord{account: account, value: value, label: label, accessible: acc}
	return 0, nil
}

func (f *fakeKeychainOps) remove(service, account, group string, dp bool) (int32, error) {
	if !f.checkGroup(group) {
		return errSecMissingEntitlement, os.ErrPermission
	}
	k := fakeKeychainKey{service, account, group, dp}
	if _, ok := f.items[k]; !ok {
		return errSecItemNotFound, nil
	}
	delete(f.items, k)
	return 0, nil
}

func (f *fakeKeychainOps) list(service, group string, dp bool) ([]keychainRecord, int32, error) {
	f.listCalls[group]++
	if !f.checkGroup(group) {
		return nil, errSecMissingEntitlement, os.ErrPermission
	}
	var out []keychainRecord
	for k, rec := range f.items {
		if k.service != service || k.group != group || k.dataProtection != dp {
			continue
		}
		if f.locked[k] {
			return nil, errSecInteractionNotAllowed, os.ErrPermission
		}
		out = append(out, rec)
	}
	if len(out) == 0 {
		return nil, errSecItemNotFound, nil
	}
	return out, 0, nil
}

func TestKeychainStoreExplicitGroupAndWildcardMigration(t *testing.T) {
	const (
		appGroup  = "LXCL4Z68GU.ai.yldm.kando.mobile"
		wildGroup = "LXCL4Z68GU.*"
		service   = "ai.yldm.kando.mobile"
		otherSvc  = "ai.yldm.other.mobile"
	)

	// Simulate an app upgraded from a build that wrote secrets into the copied
	// wildcard group "LXCL4Z68GU.*" (alongside another app's secret in the same
	// team wildcard group).
	ops := newFakeKeychainOps(appGroup, wildGroup)
	ops.items[fakeKeychainKey{service, "device-token", wildGroup, false}] = keychainRecord{
		account: "device-token", value: "tok-123", label: service, accessible: "cku",
	}
	ops.items[fakeKeychainKey{service, "nas-password", wildGroup, false}] = keychainRecord{
		account: "nas-password", value: "pw-456", label: service, accessible: "ak",
	}
	ops.items[fakeKeychainKey{otherSvc, "device-token", wildGroup, false}] = keychainRecord{
		account: "device-token", value: "other-app-secret", label: otherSvc, accessible: "ak",
	}

	store := newKeychainStore(ops, false, appGroup, []string{wildGroup})

	// Reading one account migrates every account under service into the explicit
	// appGroup, preserving accessibility and leaving other services untouched.
	got, ok, err := store.ReadSecret(driver.SecretItem{Service: service, Account: "device-token"})
	if err != nil || !ok || got != "tok-123" {
		t.Fatalf("ReadSecret(device-token) = %q, %v, %v", got, ok, err)
	}
	if got, ok, err := store.ReadSecret(driver.SecretItem{Service: service, Account: "nas-password"}); err != nil || !ok || got != "pw-456" {
		t.Fatalf("ReadSecret(nas-password) = %q, %v, %v", got, ok, err)
	}
	if ops.listCalls[wildGroup] != 1 {
		t.Fatalf("expected one-time migration list call, got %d", ops.listCalls[wildGroup])
	}
	if rec, ok := ops.items[fakeKeychainKey{service, "device-token", appGroup, false}]; !ok || rec.accessible != "cku" {
		t.Fatalf("migrated device-token record = %+v (ok=%v)", rec, ok)
	}
	if _, stillInWild := ops.items[fakeKeychainKey{service, "device-token", wildGroup, false}]; stillInWild {
		t.Fatal("device-token was not removed from wildcard group after migration")
	}
	if _, stillInWild := ops.items[fakeKeychainKey{service, "nas-password", wildGroup, false}]; stillInWild {
		t.Fatal("nas-password was not removed from wildcard group after migration")
	}
	if other, ok := ops.items[fakeKeychainKey{otherSvc, "device-token", wildGroup, false}]; !ok || other.value != "other-app-secret" {
		t.Fatalf("migration touched another app's secret: %+v (ok=%v)", other, ok)
	}

	// Next build drops the wildcard entitlement completely (only appGroup allowed):
	// all migrated secrets remain readable and new writes go to appGroup.
	nextOps := newFakeKeychainOps(appGroup)
	maps.Copy(nextOps.items, ops.items)
	nextStore := newKeychainStore(nextOps, false, appGroup, []string{wildGroup})
	if got, ok, err := nextStore.ReadSecret(driver.SecretItem{Service: service, Account: "device-token"}); err != nil || !ok || got != "tok-123" {
		t.Fatalf("post-migration ReadSecret(device-token) = %q, %v, %v", got, ok, err)
	}
	if got, ok, err := nextStore.ReadSecret(driver.SecretItem{Service: service, Account: "nas-password"}); err != nil || !ok || got != "pw-456" {
		t.Fatalf("post-migration ReadSecret(nas-password) = %q, %v, %v", got, ok, err)
	}
	// Missing entitlement on wildGroup was cached after the first attempt.
	if err := nextStore.WriteSecret(driver.SecretItem{Service: "other-svc", Account: "k"}, "v"); err != nil {
		t.Fatalf("WriteSecret: %v", err)
	}
	if nextOps.listCalls[wildGroup] != 1 {
		t.Fatalf("denied legacy group queried %d times, want 1", nextOps.listCalls[wildGroup])
	}
	if rec, ok := nextOps.items[fakeKeychainKey{"other-svc", "k", appGroup, false}]; !ok || rec.value != "v" {
		t.Fatalf("WriteSecret did not target explicit appGroup: %+v", nextOps.items)
	}
}

func TestKeychainStoreMigrationKeepsNewerDefaultAndHandlesLockedDevice(t *testing.T) {
	const (
		appGroup  = "LXCL4Z68GU.ai.yldm.kando.mobile"
		wildGroup = "LXCL4Z68GU.*"
		service   = "ai.yldm.kando.mobile"
	)

	ops := newFakeKeychainOps(appGroup, wildGroup)
	// Newer value already in explicit appGroup, stale value in wildcard.
	ops.items[fakeKeychainKey{service, "token", appGroup, false}] = keychainRecord{account: "token", value: "new"}
	ops.items[fakeKeychainKey{service, "token", wildGroup, false}] = keychainRecord{account: "token", value: "stale"}
	// One locked item and one readable item in wildcard group.
	lockedKey := fakeKeychainKey{service, "when-unlocked", wildGroup, false}
	ops.items[lockedKey] = keychainRecord{account: "when-unlocked", value: "secret-locked"}
	ops.locked[lockedKey] = true
	ops.items[fakeKeychainKey{service, "after-first-unlock", wildGroup, false}] = keychainRecord{account: "after-first-unlock", value: "secret-bg"}

	store := newKeychainStore(ops, false, appGroup, []string{wildGroup})

	// Bulk list hits errSecInteractionNotAllowed because of lockedKey, so single-item
	// fallback migrates after-first-unlock without losing lockedKey.
	if got, ok, err := store.ReadSecret(driver.SecretItem{Service: service, Account: "after-first-unlock"}); err != nil || !ok || got != "secret-bg" {
		t.Fatalf("background read while sibling locked: %q, %v, %v", got, ok, err)
	}
	// Reading token returns the newer value in appGroup.
	if got, ok, err := store.ReadSecret(driver.SecretItem{Service: service, Account: "token"}); err != nil || !ok || got != "new" {
		t.Fatalf("read newer token: %q, %v, %v", got, ok, err)
	}
	// Once unlocked, next access completes bulk migration without overwriting token.
	delete(ops.locked, lockedKey)
	if got, ok, err := store.ReadSecret(driver.SecretItem{Service: service, Account: "when-unlocked"}); err != nil || !ok || got != "secret-locked" {
		t.Fatalf("read after unlock: %q, %v, %v", got, ok, err)
	}
	if got := ops.items[fakeKeychainKey{service, "token", appGroup, false}].value; got != "new" {
		t.Fatalf("migration overwrote newer default value with %q", got)
	}
	if _, ok := ops.items[fakeKeychainKey{service, "token", wildGroup, false}]; ok {
		t.Fatal("stale wildcard copy was not cleaned up")
	}
}

func TestKeychainStoreMacOSLoginVsDataProtection(t *testing.T) {
	ops := newFakeKeychainOps("ABCDE12345.dev.example.shared")
	store := newKeychainStore(ops, true, "", nil)

	if err := store.WriteSecret(driver.SecretItem{Service: "svc", Account: "a"}, "login-val"); err != nil {
		t.Fatal(err)
	}
	if _, ok := ops.items[fakeKeychainKey{"svc", "a", "", false}]; !ok {
		t.Fatalf("macOS default write did not target login keychain: %+v", ops.items)
	}
	if err := store.WriteSecret(driver.SecretItem{Service: "svc", Account: "b", AccessGroup: "ABCDE12345.dev.example.shared"}, "dp-val"); err != nil {
		t.Fatal(err)
	}
	if _, ok := ops.items[fakeKeychainKey{"svc", "b", "ABCDE12345.dev.example.shared", true}]; !ok {
		t.Fatalf("macOS explicit AccessGroup did not target data protection keychain: %+v", ops.items)
	}
}
