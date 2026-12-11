package nativeext_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/nativeext"
)

func TestABIVersionCompatibility(t *testing.T) {
	host := nativeext.ABIVersion{Major: 1, Minor: 2}
	cases := []struct {
		ext  nativeext.ABIVersion
		want bool
	}{
		{nativeext.ABIVersion{Major: 1, Minor: 0}, true},
		{nativeext.ABIVersion{Major: 1, Minor: 2}, true},
		{nativeext.ABIVersion{Major: 1, Minor: 3}, false},
		{nativeext.ABIVersion{Major: 2, Minor: 0}, false},
		{nativeext.ABIVersion{Major: 0, Minor: 0}, false},
	}
	for _, tc := range cases {
		if got := tc.ext.CompatibleWith(host); got != tc.want {
			t.Errorf("%s.CompatibleWith(%s) = %t, want %t", tc.ext, host, got, tc.want)
		}
	}
}

func TestCHeaderEmbedded(t *testing.T) {
	h := nativeext.CHeader()
	for _, want := range []string{
		"NSGO_NATIVEEXT_ABI_MAJOR 1u",
		"NSGO_NATIVEEXT_DEFAULT_ENTRY",
		"NSGO_NATIVEEXT_ERR_TIMEOUT",
		"NSGO_NATIVEEXT_INVOKE_ASYNC",
		"nsgo_nativeext_entry_v1",
		"nsgo_nativeext_host_v1",
		"nsgo_nativeext_descriptor_v1",
	} {
		if !strings.Contains(h, want) {
			t.Errorf("CHeader() missing %q", want)
		}
	}
}

func TestParseManifestValidAndDefaults(t *testing.T) {
	const raw = `
schema_version: 1
id: com.example.sample
name: Sample Extension
version: 0.2.0
abi:
  major: 1
  minor: 0
capabilities:
  required: [log, host_service]
  optional: [engine_post, resources]
targets:
  macos_arm64:
    path: lib/macos-arm64/libsample.dylib
    sha256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
    signature: "ed25519:abc"
  windows_x64:
    path: lib/windows-x64/sample.dll
  linux_x64:
    path: lib/linux-x64/libsample.so
`
	m, err := nativeext.ParseManifest([]byte(raw))
	if err != nil {
		t.Fatalf("ParseManifest: %v", err)
	}
	if m.Entry != nativeext.DefaultEntrySymbol {
		t.Errorf("Entry = %q, want %q", m.Entry, nativeext.DefaultEntrySymbol)
	}
	if m.UnloadPolicy != nativeext.UnloadResident {
		t.Errorf("UnloadPolicy = %q, want %q", m.UnloadPolicy, nativeext.UnloadResident)
	}
	if got := m.Targets["macos_arm64"].Format; got != nativeext.FormatDylib {
		t.Errorf("macos_arm64 format = %q, want dylib", got)
	}
	if got := m.Targets["windows_x64"].Format; got != nativeext.FormatDLL {
		t.Errorf("windows_x64 format = %q, want dll", got)
	}
	if got := m.Targets["linux_x64"].Format; got != nativeext.FormatSO {
		t.Errorf("linux_x64 format = %q, want so", got)
	}
	req, err := m.RequiredCapabilities()
	if err != nil || req != (nativeext.CapLog|nativeext.CapHostService) {
		t.Fatalf("RequiredCapabilities = (%v, %v)", req, err)
	}
	opt, err := m.OptionalCapabilities()
	if err != nil || opt != (nativeext.CapEnginePost|nativeext.CapResources) {
		t.Fatalf("OptionalCapabilities = (%v, %v)", opt, err)
	}
}

func TestParseManifestRejectsInvalid(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{
			name: "unknown_field",
			yaml: "schema_version: 1\nid: a\nname: a\nversion: 1\nabi: {major: 1, minor: 0}\nunknown_key: true\ntargets:\n  macos_arm64:\n    path: a.dylib\n",
		},
		{
			name: "wrong_schema_version",
			yaml: "schema_version: 2\nid: a\nname: a\nversion: 1\nabi: {major: 1, minor: 0}\ntargets:\n  macos_arm64:\n    path: a.dylib\n",
		},
		{
			name: "unknown_capability",
			yaml: "schema_version: 1\nid: a\nname: a\nversion: 1\nabi: {major: 1, minor: 0}\ncapabilities:\n  required: [root_shell]\ntargets:\n  macos_arm64:\n    path: a.dylib\n",
		},
		{
			name: "bad_format_for_target",
			yaml: "schema_version: 1\nid: a\nname: a\nversion: 1\nabi: {major: 1, minor: 0}\ntargets:\n  macos_arm64:\n    path: a.dll\n    format: dll\n",
		},
		{
			name: "unknown_target",
			yaml: "schema_version: 1\nid: a\nname: a\nversion: 1\nabi: {major: 1, minor: 0}\ntargets:\n  ios:\n    path: a.dylib\n",
		},
		{
			name: "bad_sha256",
			yaml: "schema_version: 1\nid: a\nname: a\nversion: 1\nabi: {major: 1, minor: 0}\ntargets:\n  macos_arm64:\n    path: a.dylib\n    sha256: nothex\n",
		},
		{
			name: "bad_unload_policy",
			yaml: "schema_version: 1\nid: a\nname: a\nversion: 1\nabi: {major: 1, minor: 0}\nunload_policy: always\ntargets:\n  macos_arm64:\n    path: a.dylib\n",
		},
		{
			name: "trailing_document",
			yaml: "schema_version: 1\nid: a\nname: a\nversion: 1\nabi: {major: 1, minor: 0}\ntargets:\n  macos_arm64:\n    path: a.dylib\n---\nextra: 1\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := nativeext.ParseManifest([]byte(tc.yaml)); !errors.Is(err, nativeext.ErrInvalidManifest) {
				t.Errorf("ParseManifest(%s) err = %v, want ErrInvalidManifest", tc.name, err)
			}
		})
	}
}

func TestManifestResolveTargetAndPathTraversal(t *testing.T) {
	dir := t.TempDir()
	m, err := nativeext.ParseManifest([]byte(`
schema_version: 1
id: com.example.traverser
name: Traverser
version: 0.1.0
abi: {major: 1, minor: 0}
targets:
  macos_arm64:
    path: ../outside.dylib
  linux_x64:
    path: lib/ok.so
`))
	if err != nil {
		t.Fatalf("ParseManifest: %v", err)
	}
	m.Dir = dir

	if _, _, err := m.ResolveTarget("macos_arm64"); !errors.Is(err, nativeext.ErrInvalidManifest) {
		t.Errorf("ResolveTarget escaping path err = %v, want ErrInvalidManifest", err)
	}
	art, p, err := m.ResolveTarget("linux_x64")
	if err != nil {
		t.Fatalf("ResolveTarget linux_x64: %v", err)
	}
	if art.Format != nativeext.FormatSO || p != filepath.Join(dir, "lib", "ok.so") {
		t.Errorf("resolved = (%v, %q)", art.Format, p)
	}
	if _, _, err := m.ResolveTarget("windows_x64"); !errors.Is(err, nativeext.ErrTargetUnsupported) {
		t.Errorf("ResolveTarget missing target err = %v, want ErrTargetUnsupported", err)
	}
}

func TestVerifyFileSHA256(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "module.bin")
	if err := os.WriteFile(file, []byte("nsgo native extension payload"), 0o600); err != nil {
		t.Fatal(err)
	}
	sum, err := nativeext.FileSHA256(file)
	if err != nil {
		t.Fatalf("FileSHA256: %v", err)
	}
	got, err := nativeext.VerifyFileSHA256(file, "sha256:"+strings.ToUpper(sum))
	if err != nil || got != sum {
		t.Fatalf("VerifyFileSHA256 valid = (%q, %v), want %q", got, err, sum)
	}
	bad := strings.Repeat("0", 64)
	if _, err := nativeext.VerifyFileSHA256(file, bad); !errors.Is(err, nativeext.ErrIntegrityFailed) {
		t.Errorf("VerifyFileSHA256 mismatch err = %v, want ErrIntegrityFailed", err)
	}
}
