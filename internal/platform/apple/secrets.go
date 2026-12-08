//go:build darwin

package apple

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Keychain keeps an app's secrets as generic passwords of the keychain through Security.framework, in the process, as the item's access control trusts the binary that wrote it: kSecClassGenericPassword with the item's kSecAttrService and kSecAttrAccount, labeled with the service, as MyGo's App.Secrets and keytar keep them, so an app keeps reading what they wrote.
//
// macOS keeps default secrets in the login keychain, which needs no entitlement; an AccessGroup takes them to the data protection keychain instead, which needs a signed app with the keychain-access-groups entitlement (unsigned builds get errSecMissingEntitlement), and only there does Accessible apply. iOS, tvOS and watchOS have only the data protection keychain and always address items with an explicit kSecAttrAccessGroup (the app's application-identifier unless AccessGroup is set), migrating items written under an earlier wildcard keychain-access-groups entitlement on first access.
type Keychain struct{}

const (
	errSecItemNotFound          = -25300
	errSecDuplicateItem         = -25299
	errSecInteractionNotAllowed = -25308
	errSecMissingEntitlement    = -34018

	lcCodeSignature             = 0x1d
	csMagicEmbeddedSignature    = 0xfade0cc0
	csMagicEmbeddedEntitlements = 0xfade7171
	csSlotEntitlements          = 5
	maxCodeSignatureSize        = 4 << 20
)

// keychainAPI is Security.framework's functions and keys, loaded with the first secret.
type keychainAPI struct {
	err                                  error
	add, copy, update, del, message      uintptr
	class, genericPassword               uintptr
	service, account, label, accessGroup uintptr
	accessible                           uintptr
	accessibleValues                     map[driver.SecretAccessible]uintptr
	accessibleByName                     map[string]uintptr
	valueData, returnData, returnAttrs   uintptr
	matchLimit, matchLimitOne            uintptr
	matchLimitAll                        uintptr
	dataProtection, cfTrue               uintptr
}

var (
	keychainOnce      sync.Once
	keychainVal       *keychainAPI
	keychainStoreOnce sync.Once
	defaultKeychain   *keychainStore
)

func keychain() *keychainAPI {
	keychainOnce.Do(func() {
		keychainVal = func() *keychainAPI {
			lib, err := purego.Dlopen("/System/Library/Frameworks/Security.framework/Security", purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				return &keychainAPI{err: fmt.Errorf("keychain: Security.framework: %w: %w", err, driver.ErrNoSecretStore)}
			}
			cf := load("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation")
			k := &keychainAPI{
				add:     symbol(lib, "SecItemAdd"),
				copy:    symbol(lib, "SecItemCopyMatching"),
				update:  symbol(lib, "SecItemUpdate"),
				del:     symbol(lib, "SecItemDelete"),
				message: symbol(lib, "SecCopyErrorMessageString"),

				class:           constant(lib, "kSecClass"),
				genericPassword: constant(lib, "kSecClassGenericPassword"),
				service:         constant(lib, "kSecAttrService"),
				account:         constant(lib, "kSecAttrAccount"),
				label:           constant(lib, "kSecAttrLabel"),
				accessGroup:     constant(lib, "kSecAttrAccessGroup"),
				accessible:      constant(lib, "kSecAttrAccessible"),
				valueData:       constant(lib, "kSecValueData"),
				returnData:      constant(lib, "kSecReturnData"),
				returnAttrs:     constant(lib, "kSecReturnAttributes"),
				matchLimit:      constant(lib, "kSecMatchLimit"),
				matchLimitOne:   constant(lib, "kSecMatchLimitOne"),
				matchLimitAll:   constant(lib, "kSecMatchLimitAll"),
				dataProtection:  constant(lib, "kSecUseDataProtectionKeychain"),
				cfTrue:          constant(cf, "kCFBooleanTrue"),
			}
			k.accessibleValues = map[driver.SecretAccessible]uintptr{
				driver.SecretWhenUnlocked:                   constant(lib, "kSecAttrAccessibleWhenUnlocked"),
				driver.SecretAfterFirstUnlock:               constant(lib, "kSecAttrAccessibleAfterFirstUnlock"),
				driver.SecretWhenUnlockedThisDeviceOnly:     constant(lib, "kSecAttrAccessibleWhenUnlockedThisDeviceOnly"),
				driver.SecretAfterFirstUnlockThisDeviceOnly: constant(lib, "kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly"),
				driver.SecretWhenPasscodeSetThisDeviceOnly:  constant(lib, "kSecAttrAccessibleWhenPasscodeSetThisDeviceOnly"),
			}
			k.accessibleByName = make(map[string]uintptr, len(k.accessibleValues))
			withPool(func() {
				for _, ref := range k.accessibleValues {
					if ref != 0 {
						if name := GoString(objc.ID(ref)); name != "" {
							k.accessibleByName[name] = ref
						}
					}
				}
			})
			return k
		}()
	})
	return keychainVal
}

// macOS's login keychain is file-based; its data protection keychain is the only one iOS, tvOS and watchOS have.
var onMac = runtime.GOOS == "darwin"

type processEntitlements struct {
	appID                string
	teamID               string
	keychainAccessGroups []string
}

func currentKeychainStore() (*keychainStore, error) {
	k := keychain()
	if k.err != nil {
		return nil, k.err
	}
	keychainStoreOnce.Do(func() {
		var ents processEntitlements
		if !onMac {
			if exe, err := os.Executable(); err == nil {
				ents = readMachOEntitlements(exe)
			}
		}
		defaultGroup, legacyGroups := defaultAndLegacyGroups(onMac, ents)
		defaultKeychain = newKeychainStore(k, onMac, defaultGroup, legacyGroups)
	})
	return defaultKeychain, nil
}

// defaultAndLegacyGroups picks the explicit access group used when
// item.AccessGroup is empty, and any wildcard legacy groups to migrate from.
// macOS leaves defaultGroup empty to stay on the file-based login keychain;
// iOS, tvOS and watchOS pin writes and reads to the bundle's
// application-identifier so storage never depends on entitlement order.
func defaultAndLegacyGroups(mac bool, ents processEntitlements) (defaultGroup string, legacyGroups []string) {
	if mac || ents.appID == "" {
		return "", nil
	}
	defaultGroup = ents.appID
	addLegacy := func(g string) {
		if g == "" || g == defaultGroup || slices.Contains(legacyGroups, g) {
			return
		}
		legacyGroups = append(legacyGroups, g)
	}
	for _, g := range ents.keychainAccessGroups {
		if strings.HasSuffix(g, ".*") {
			addLegacy(g)
		}
	}
	team := ents.teamID
	if team == "" && hasAppleTeamPrefix(defaultGroup) {
		team = defaultGroup[:10]
	}
	if team != "" {
		addLegacy(team + ".*")
	}
	return defaultGroup, legacyGroups
}

// hasAppleTeamPrefix reports whether s starts with a 10-character Apple Team ID
// followed by a dot, as in "LXCL4Z68GU.ai.yldm.kando.mobile".
func hasAppleTeamPrefix(s string) bool {
	if len(s) < 12 || s[10] != '.' {
		return false
	}
	for i := range 10 {
		c := s[i]
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

// readMachOEntitlements reads the signed entitlements (LC_CODE_SIGNATURE's XML
// slot, or __TEXT,__entitlements for simulator executables) from the Mach-O
// executable at path.
func readMachOEntitlements(path string) processEntitlements {
	f, err := os.Open(path)
	if err != nil {
		return processEntitlements{}
	}
	defer f.Close()
	return readMachOEntitlementsFromReader(f)
}

func readMachOEntitlementsFromReader(r io.ReaderAt) processEntitlements {
	var (
		mf          *macho.File
		sliceOffset int64
	)
	if fat, err := macho.NewFatFile(r); err == nil && len(fat.Arches) > 0 {
		picked := fat.Arches[0]
		wantCPU := macho.CpuArm64
		if runtime.GOARCH == "amd64" {
			wantCPU = macho.CpuAmd64
		}
		for _, arch := range fat.Arches {
			if arch.Cpu == wantCPU {
				picked = arch
				break
			}
		}
		mf = picked.File
		sliceOffset = int64(picked.Offset)
	} else if thin, err := macho.NewFile(r); err == nil {
		mf = thin
	} else {
		return processEntitlements{}
	}
	for _, load := range mf.Loads {
		raw := load.Raw()
		if len(raw) < 16 || mf.ByteOrder.Uint32(raw[:4]) != lcCodeSignature {
			continue
		}
		dataOff := mf.ByteOrder.Uint32(raw[8:12])
		dataSize := mf.ByteOrder.Uint32(raw[12:16])
		if dataSize == 0 || dataSize > maxCodeSignatureSize {
			continue
		}
		blob := make([]byte, dataSize)
		if _, err := r.ReadAt(blob, sliceOffset+int64(dataOff)); err != nil && !errors.Is(err, io.EOF) {
			continue
		}
		if xmlData := extractCodeSignatureEntitlements(blob); len(xmlData) > 0 {
			if ents := parseEntitlementsPlist(xmlData); ents.appID != "" || len(ents.keychainAccessGroups) > 0 {
				return ents
			}
		}
	}
	for _, sec := range mf.Sections {
		if sec.Seg == "__TEXT" && sec.Name == "__entitlements" {
			if data, err := sec.Data(); err == nil && len(data) > 0 {
				return parseEntitlementsPlist(data)
			}
		}
	}
	return processEntitlements{}
}

// extractCodeSignatureEntitlements extracts the XML entitlements plist from a
// Mach-O LC_CODE_SIGNATURE SuperBlob.
func extractCodeSignatureEntitlements(superBlob []byte) []byte {
	if len(superBlob) < 12 {
		return nil
	}
	if binary.BigEndian.Uint32(superBlob[0:4]) != csMagicEmbeddedSignature {
		return nil
	}
	count := binary.BigEndian.Uint32(superBlob[8:12])
	for i := range count {
		idx := 12 + int(i)*8
		if idx+8 > len(superBlob) {
			break
		}
		slotType := binary.BigEndian.Uint32(superBlob[idx : idx+4])
		offset := binary.BigEndian.Uint32(superBlob[idx+4 : idx+8])
		if slotType != csSlotEntitlements {
			continue
		}
		off := int(offset)
		if off < 0 || off+8 > len(superBlob) {
			continue
		}
		if binary.BigEndian.Uint32(superBlob[off:off+4]) != csMagicEmbeddedEntitlements {
			continue
		}
		blobLen := int(binary.BigEndian.Uint32(superBlob[off+4 : off+8]))
		if blobLen < 8 || off+blobLen > len(superBlob) {
			continue
		}
		return superBlob[off+8 : off+blobLen]
	}
	return nil
}

// parseEntitlementsPlist decodes application-identifier, team-identifier and
// keychain-access-groups from an Apple XML entitlements property list.
func parseEntitlementsPlist(data []byte) processEntitlements {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	readText := func() (string, error) {
		var b strings.Builder
		for {
			t, err := d.Token()
			if err != nil {
				return "", err
			}
			switch t := t.(type) {
			case xml.CharData:
				b.Write(t)
			case xml.EndElement:
				return b.String(), nil
			}
		}
	}
	nextElem := func() (xml.StartElement, bool, error) {
		for {
			t, err := d.Token()
			if err != nil {
				return xml.StartElement{}, false, err
			}
			switch t := t.(type) {
			case xml.StartElement:
				return t, true, nil
			case xml.EndElement:
				return xml.StartElement{}, false, nil
			}
		}
	}
	var skip func(start xml.StartElement) error
	skip = func(start xml.StartElement) error {
		depth := 1
		for depth > 0 {
			t, err := d.Token()
			if err != nil {
				return err
			}
			switch t.(type) {
			case xml.StartElement:
				depth++
			case xml.EndElement:
				depth--
			}
		}
		return nil
	}
	readStrings := func() ([]string, error) {
		var out []string
		for {
			elem, ok, err := nextElem()
			if err != nil || !ok {
				return out, err
			}
			if elem.Name.Local == "string" {
				s, err := readText()
				if err != nil {
					return out, err
				}
				if s != "" {
					out = append(out, s)
				}
			} else if err := skip(elem); err != nil {
				return out, err
			}
		}
	}
	var ents processEntitlements
	for {
		start, ok, err := nextElem()
		if err != nil || !ok {
			break
		}
		if start.Name.Local != "dict" {
			continue
		}
		for {
			keyElem, ok, err := nextElem()
			if err != nil || !ok {
				break
			}
			if keyElem.Name.Local != "key" {
				_ = skip(keyElem)
				continue
			}
			key, err := readText()
			if err != nil {
				break
			}
			valElem, ok, err := nextElem()
			if err != nil || !ok {
				break
			}
			switch key {
			case "application-identifier", "com.apple.application-identifier":
				if valElem.Name.Local == "string" {
					if s, err := readText(); err == nil && s != "" && (key == "application-identifier" || ents.appID == "") {
						ents.appID = s
					}
				} else {
					_ = skip(valElem)
				}
			case "com.apple.developer.team-identifier":
				if valElem.Name.Local == "string" {
					if s, err := readText(); err == nil && s != "" {
						ents.teamID = s
					}
				} else {
					_ = skip(valElem)
				}
			case "keychain-access-groups":
				if valElem.Name.Local == "array" {
					if groups, err := readStrings(); err == nil {
						ents.keychainAccessGroups = groups
					}
				} else {
					_ = skip(valElem)
				}
			default:
				_ = skip(valElem)
			}
		}
		break
	}
	if ents.teamID == "" && hasAppleTeamPrefix(ents.appID) {
		ents.teamID = ents.appID[:10]
	}
	return ents
}

type keychainRecord struct {
	account    string
	value      string
	label      string
	accessible string
}

type keychainOps interface {
	read(service, account, accessGroup string, dataProtection bool) (value string, ok bool, status int32, err error)
	readRecord(service, account, accessGroup string, dataProtection bool) (rec keychainRecord, ok bool, status int32, err error)
	write(service, account, accessGroup, label, value string, accessible driver.SecretAccessible, rawAccessible string, dataProtection, addOnly bool) (status int32, err error)
	remove(service, account, accessGroup string, dataProtection bool) (status int32, err error)
	list(service, accessGroup string, dataProtection bool) (records []keychainRecord, status int32, err error)
}

type keychainStore struct {
	ops          keychainOps
	onMac        bool
	defaultGroup string
	legacyGroups []string

	mu           sync.Mutex
	migrated     map[string]bool
	deniedGroups map[string]bool
}

func newKeychainStore(ops keychainOps, mac bool, defaultGroup string, legacyGroups []string) *keychainStore {
	return &keychainStore{
		ops:          ops,
		onMac:        mac,
		defaultGroup: defaultGroup,
		legacyGroups: slices.Clone(legacyGroups),
		migrated:     map[string]bool{},
		deniedGroups: map[string]bool{},
	}
}

func (s *keychainStore) resolveGroup(item driver.SecretItem) (group string, useDefault, dataProtection bool) {
	if item.AccessGroup != "" {
		return item.AccessGroup, false, s.onMac
	}
	if s.onMac {
		return "", false, false
	}
	return s.defaultGroup, s.defaultGroup != "", false
}

// migrateService moves all items under service from any accessible legacy
// wildcard group into defaultGroup on first access. It returns true when every
// legacy group has been checked and drained (or confirmed inaccessible).
func (s *keychainStore) migrateService(service string) bool {
	if s.defaultGroup == "" || len(s.legacyGroups) == 0 {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.migrated[service] {
		return true
	}
	complete := true
	for _, legacy := range s.legacyGroups {
		if s.deniedGroups[legacy] {
			continue
		}
		records, status, _ := s.ops.list(service, legacy, false)
		switch status {
		case errSecMissingEntitlement:
			s.deniedGroups[legacy] = true
		case errSecItemNotFound:
		case 0:
			for _, rec := range records {
				label := rec.label
				if label == "" {
					label = service
				}
				addStatus, _ := s.ops.write(service, rec.account, s.defaultGroup, label, rec.value, driver.SecretAccessibleDefault, rec.accessible, false, true)
				if addStatus == 0 || addStatus == errSecDuplicateItem {
					delStatus, _ := s.ops.remove(service, rec.account, legacy, false)
					if delStatus != 0 && delStatus != errSecItemNotFound {
						complete = false
					}
				} else {
					complete = false
				}
			}
		default:
			complete = false
		}
	}
	if complete {
		s.migrated[service] = true
	}
	return complete
}

func (s *keychainStore) migrateSingleAccount(service, account string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, legacy := range s.legacyGroups {
		if s.deniedGroups[legacy] {
			continue
		}
		rec, ok, status, _ := s.ops.readRecord(service, account, legacy, false)
		if status == errSecMissingEntitlement {
			s.deniedGroups[legacy] = true
			continue
		}
		if !ok {
			continue
		}
		label := rec.label
		if label == "" {
			label = service
		}
		addStatus, _ := s.ops.write(service, account, s.defaultGroup, label, rec.value, driver.SecretAccessibleDefault, rec.accessible, false, true)
		if addStatus == 0 || addStatus == errSecDuplicateItem {
			_, _ = s.ops.remove(service, account, legacy, false)
		}
		return rec.value, true
	}
	return "", false
}

func (s *keychainStore) cleanupLegacyAccount(service, account string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, legacy := range s.legacyGroups {
		if s.deniedGroups[legacy] {
			continue
		}
		status, _ := s.ops.remove(service, account, legacy, false)
		if status == errSecMissingEntitlement {
			s.deniedGroups[legacy] = true
		}
	}
}

func (s *keychainStore) ReadSecret(item driver.SecretItem) (string, bool, error) {
	group, useDefault, dp := s.resolveGroup(item)
	migrated := true
	if useDefault {
		migrated = s.migrateService(item.Service)
	}
	val, ok, status, err := s.ops.read(item.Service, item.Account, group, dp)
	if err != nil {
		return "", false, err
	}
	if ok {
		return val, true, nil
	}
	if useDefault && !migrated && status == errSecItemNotFound {
		if v, found := s.migrateSingleAccount(item.Service, item.Account); found {
			return v, true, nil
		}
	}
	return "", false, nil
}

func (s *keychainStore) WriteSecret(item driver.SecretItem, value string) error {
	group, useDefault, dp := s.resolveGroup(item)
	migrated := true
	if useDefault {
		migrated = s.migrateService(item.Service)
	}
	if _, err := s.ops.write(item.Service, item.Account, group, item.Service, value, item.Accessible, "", dp, false); err != nil {
		return err
	}
	if useDefault && !migrated {
		s.cleanupLegacyAccount(item.Service, item.Account)
	}
	return nil
}

func (s *keychainStore) DeleteSecret(item driver.SecretItem) error {
	group, useDefault, dp := s.resolveGroup(item)
	migrated := true
	if useDefault {
		migrated = s.migrateService(item.Service)
	}
	if _, err := s.ops.remove(item.Service, item.Account, group, dp); err != nil {
		return err
	}
	if useDefault && !migrated {
		s.cleanupLegacyAccount(item.Service, item.Account)
	}
	return nil
}

// query returns an autoreleased dictionary that matches service, optional
// account, optional accessGroup, and optional data protection keychain flag.
func (k *keychainAPI) query(service, account, accessGroup string, dataProtection bool) objc.ID {
	q := objc.ID(Class("NSMutableDictionary")).Send(Sel("dictionary"))
	set := func(key uintptr, v objc.ID) { q.Send(Sel("setObject:forKey:"), v, objc.ID(key)) }
	set(k.class, objc.ID(k.genericPassword))
	set(k.service, NSString(service))
	if account != "" {
		set(k.account, NSString(account))
	}
	if accessGroup != "" {
		set(k.accessGroup, NSString(accessGroup))
		if dataProtection {
			set(k.dataProtection, objc.ID(k.cfTrue))
		}
	}
	return q
}

// setAccessible sets kSecAttrAccessible in d when applicable.
func (k *keychainAPI) setAccessible(d objc.ID, accessible driver.SecretAccessible, rawAccessible string, dataProtection bool) {
	if onMac && !dataProtection {
		return
	}
	if rawAccessible != "" {
		if v, ok := k.accessibleByName[rawAccessible]; ok && v != 0 {
			d.Send(Sel("setObject:forKey:"), objc.ID(v), objc.ID(k.accessible))
		} else {
			d.Send(Sel("setObject:forKey:"), NSString(rawAccessible), objc.ID(k.accessible))
		}
		return
	}
	if v := k.accessibleValues[accessible]; v != 0 {
		d.Send(Sel("setObject:forKey:"), objc.ID(v), objc.ID(k.accessible))
	}
}

// status is an OSStatus as an error with the system's message, nil for success.
func (k *keychainAPI) status(op string, r uintptr) error {
	s := int32(uint32(r))
	if s == 0 {
		return nil
	}
	msg := ""
	if str, _, _ := purego.SyscallN(k.message, uintptr(s), 0); str != 0 {
		msg = GoString(objc.ID(str))
		Release(str)
	}
	if msg == "" {
		msg = "unknown error"
	}
	return fmt.Errorf("keychain: %s: %s (OSStatus %d)", op, msg, s)
}

func (k *keychainAPI) read(service, account, accessGroup string, dataProtection bool) (value string, ok bool, status int32, err error) {
	withPool(func() {
		q := k.query(service, account, accessGroup, dataProtection)
		q.Send(Sel("setObject:forKey:"), objc.ID(k.cfTrue), objc.ID(k.returnData))
		q.Send(Sel("setObject:forKey:"), objc.ID(k.matchLimitOne), objc.ID(k.matchLimit))
		var data uintptr
		r, _, _ := purego.SyscallN(k.copy, uintptr(q), uintptr(unsafe.Pointer(&data)))
		status = int32(uint32(r))
		if status == errSecItemNotFound {
			return
		}
		if err = k.status("read", r); err != nil {
			return
		}
		if data == 0 {
			err = errors.New("keychain: read: the item holds no data")
			return
		}
		value, ok = string(Bytes(objc.ID(data))), true
		Release(data)
	})
	return value, ok, status, err
}

func (k *keychainAPI) extractRecord(d objc.ID) (keychainRecord, bool) {
	if d == 0 {
		return keychainRecord{}, false
	}
	data := d.Send(Sel("objectForKey:"), objc.ID(k.valueData))
	if data == 0 {
		return keychainRecord{}, false
	}
	acct := GoString(d.Send(Sel("objectForKey:"), objc.ID(k.account)))
	if acct == "" {
		return keychainRecord{}, false
	}
	return keychainRecord{
		account:    acct,
		value:      string(Bytes(data)),
		label:      GoString(d.Send(Sel("objectForKey:"), objc.ID(k.label))),
		accessible: GoString(d.Send(Sel("objectForKey:"), objc.ID(k.accessible))),
	}, true
}

func (k *keychainAPI) readRecord(service, account, accessGroup string, dataProtection bool) (rec keychainRecord, ok bool, status int32, err error) {
	withPool(func() {
		q := k.query(service, account, accessGroup, dataProtection)
		q.Send(Sel("setObject:forKey:"), objc.ID(k.cfTrue), objc.ID(k.returnAttrs))
		q.Send(Sel("setObject:forKey:"), objc.ID(k.cfTrue), objc.ID(k.returnData))
		q.Send(Sel("setObject:forKey:"), objc.ID(k.matchLimitOne), objc.ID(k.matchLimit))
		var result uintptr
		r, _, _ := purego.SyscallN(k.copy, uintptr(q), uintptr(unsafe.Pointer(&result)))
		status = int32(uint32(r))
		if status != 0 {
			if status != errSecItemNotFound {
				err = k.status("read", r)
			}
			return
		}
		if result == 0 {
			return
		}
		defer Release(result)
		rec, ok = k.extractRecord(objc.ID(result))
	})
	return rec, ok, status, err
}

func (k *keychainAPI) list(service, accessGroup string, dataProtection bool) (records []keychainRecord, status int32, err error) {
	withPool(func() {
		q := k.query(service, "", accessGroup, dataProtection)
		q.Send(Sel("setObject:forKey:"), objc.ID(k.cfTrue), objc.ID(k.returnAttrs))
		q.Send(Sel("setObject:forKey:"), objc.ID(k.cfTrue), objc.ID(k.returnData))
		q.Send(Sel("setObject:forKey:"), objc.ID(k.matchLimitAll), objc.ID(k.matchLimit))
		var result uintptr
		r, _, _ := purego.SyscallN(k.copy, uintptr(q), uintptr(unsafe.Pointer(&result)))
		status = int32(uint32(r))
		if status != 0 {
			if status != errSecItemNotFound {
				err = k.status("list", r)
			}
			return
		}
		if result == 0 {
			return
		}
		defer Release(result)
		obj := objc.ID(result)
		if objc.Send[bool](obj, Sel("isKindOfClass:"), objc.ID(Class("NSArray"))) {
			count := int(objc.Send[uint](obj, Sel("count")))
			records = make([]keychainRecord, 0, count)
			for i := range count {
				if rec, ok := k.extractRecord(obj.Send(Sel("objectAtIndex:"), i)); ok {
					records = append(records, rec)
				}
			}
		} else if objc.Send[bool](obj, Sel("isKindOfClass:"), objc.ID(Class("NSDictionary"))) {
			if rec, ok := k.extractRecord(obj); ok {
				records = []keychainRecord{rec}
			}
		}
	})
	return records, status, err
}

func (k *keychainAPI) write(service, account, accessGroup, label, value string, accessible driver.SecretAccessible, rawAccessible string, dataProtection, addOnly bool) (status int32, err error) {
	withPool(func() {
		data := NSData([]byte(value))
		if !addOnly {
			change := objc.ID(Class("NSMutableDictionary")).Send(Sel("dictionary"))
			change.Send(Sel("setObject:forKey:"), data, objc.ID(k.valueData))
			k.setAccessible(change, accessible, rawAccessible, dataProtection)
			r, _, _ := purego.SyscallN(k.update, uintptr(k.query(service, account, accessGroup, dataProtection)), uintptr(change))
			status = int32(uint32(r))
			if status != errSecItemNotFound {
				err = k.status("update", r)
				return
			}
		}
		add := k.query(service, account, accessGroup, dataProtection)
		add.Send(Sel("setObject:forKey:"), data, objc.ID(k.valueData))
		if label != "" {
			add.Send(Sel("setObject:forKey:"), NSString(label), objc.ID(k.label))
		}
		k.setAccessible(add, accessible, rawAccessible, dataProtection)
		r, _, _ := purego.SyscallN(k.add, uintptr(add), 0)
		status = int32(uint32(r))
		if status == errSecDuplicateItem && !addOnly {
			// Another thread or process added it since the update.
			change := objc.ID(Class("NSMutableDictionary")).Send(Sel("dictionary"))
			change.Send(Sel("setObject:forKey:"), data, objc.ID(k.valueData))
			k.setAccessible(change, accessible, rawAccessible, dataProtection)
			r, _, _ = purego.SyscallN(k.update, uintptr(k.query(service, account, accessGroup, dataProtection)), uintptr(change))
			status = int32(uint32(r))
			err = k.status("update", r)
			return
		}
		if status != 0 && !(addOnly && status == errSecDuplicateItem) {
			err = k.status("add", r)
		}
	})
	return status, err
}

func (k *keychainAPI) remove(service, account, accessGroup string, dataProtection bool) (status int32, err error) {
	withPool(func() {
		r, _, _ := purego.SyscallN(k.del, uintptr(k.query(service, account, accessGroup, dataProtection)))
		status = int32(uint32(r))
		if status != errSecItemNotFound {
			err = k.status("delete", r)
		}
	})
	return status, err
}

func (Keychain) ReadSecret(item driver.SecretItem) (string, bool, error) {
	s, err := currentKeychainStore()
	if err != nil {
		return "", false, err
	}
	return s.ReadSecret(item)
}

func (Keychain) WriteSecret(item driver.SecretItem, value string) error {
	s, err := currentKeychainStore()
	if err != nil {
		return err
	}
	return s.WriteSecret(item, value)
}

func (Keychain) DeleteSecret(item driver.SecretItem) error {
	s, err := currentKeychainStore()
	if err != nil {
		return err
	}
	return s.DeleteSecret(item)
}
