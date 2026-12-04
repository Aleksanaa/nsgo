package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/toolplugin"
	"github.com/nsgo-dev/nsgo/tsx/pkg"
)

// run runs nsgo tsx with args and returns its exit status and what it printed.
func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	stdout, stderr = &out, &errOut
	t.Cleanup(func() { stdout, stderr = os.Stdout, os.Stderr })
	code := command(args)
	return code, out.String(), errOut.String()
}

// keys are key pairs as nsgo tsx keygen prints them, by name: the secret ones go in the environment, the public ones in flags.
func keys(t *testing.T, names ...string) (secret, public map[string]string) {
	t.Helper()
	secret, public = map[string]string{}, map[string]string{}
	for _, name := range names {
		code, out, errOut := run(t, "keygen")
		var s, p string
		if _, err := fmt.Sscanf(out, "public: %s\nsecret: %s\n", &p, &s); code != 0 || err != nil {
			t.Fatalf("keygen: %d, %q, %s: %v", code, out, errOut, err)
		}
		pub, err := pkg.DecodePublicKey(p)
		if err != nil {
			t.Fatal(err)
		}
		key, err := pkg.DecodeSecretKey(s)
		if err != nil || !key.Public().(ed25519.PublicKey).Equal(pub) {
			t.Fatalf("the secret key %q is not the public one's: %v", s, err)
		}
		secret[name], public[name] = s, p
	}
	return secret, public
}

func TestCapabilitiesAreReadStrictly(t *testing.T) {
	var s settings
	err := (&toolplugin.Request{Name: "tsx", Settings: json.RawMessage(`{"capabilities": {"camera": true}}`)}).Decode(&s)
	if !errors.Is(err, pkg.ErrFormat) || !strings.Contains(err.Error(), "nsgo.yaml: plugins: tsx:") {
		t.Fatalf("an unknown capability: %v", err)
	}
	s = settings{}
	if err := (&toolplugin.Request{Name: "tsx", Settings: json.RawMessage(`{"capabilities": {"open_url": {"schemes": ["mailto"]}, "status_bar": true}}`)}).Decode(&s); err != nil {
		t.Fatal(err)
	}
	if c := s.Capabilities.Capabilities; c == nil || !c.StatusBar || !c.Allows("openUrl", "mailto:a@b.c", "") || c.Allows("openUrl", "https://example.com", "") {
		t.Fatalf("snake_case capabilities read as %+v", c)
	}
	// A hook refuses them, as nsgo build would.
	if _, err := handle(&toolplugin.Request{Hook: toolplugin.Watch, Name: "tsx", Settings: json.RawMessage(`{"capabilities": {"camera": true}}`)}); err == nil {
		t.Fatal("a hook took an unknown capability")
	}
}

func TestCommandsTakeTheirArguments(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{nil, 2, "nsgo tsx publish"},
		{[]string{"sign"}, 2, "no command sign"},
		{[]string{"keygen", "extra"}, 1, "takes no positional arguments"},
		{[]string{"certify", "-nope"}, 2, "flag provided but not defined"},
		{[]string{"verify"}, 1, "takes 1 to 1 arguments"},
		{[]string{"publish", "app", "-cert", "c"}, 1, "flags go before the path"},
		{[]string{"publish", "a", "b"}, 1, "takes 0 to 1 arguments"},
	} {
		code, _, errOut := run(t, c.args...)
		if code != c.code || !strings.Contains(errOut, c.want) {
			t.Errorf("%q: exit %d, %q; want %d and %q", c.args, code, errOut, c.code, c.want)
		}
	}
}

func TestPublishVerifyRevoke(t *testing.T) {
	dir := t.TempDir()
	at := func(name string) string { return filepath.Join(dir, name) }
	secret, public := keys(t, "root", "release", "platform-root", "platform")
	t.Setenv("NSGO_ROOT_KEY", "")
	if err := certify(certifyOptions{key: public["release"], apps: "com.example.*", days: 30, out: at("release.cert")}); err == nil || !strings.Contains(err.Error(), "NSGO_ROOT_KEY") {
		t.Fatalf("certified without a root: %v", err)
	}
	t.Setenv("NSGO_ROOT_KEY", secret["root"])
	if err := certify(certifyOptions{key: at("release.pub"), apps: "com.example.*", days: 30, out: at("release.cert")}); err == nil {
		t.Fatal("certified a key file's name")
	}
	if err := certify(certifyOptions{key: public["release"], apps: "com.example.*", days: 30, out: at("release.cert")}); err != nil {
		t.Fatal(err)
	}
	app := at("app")
	writeFiles(t, app, map[string]string{
		"nsgo.yaml": `name: Plugin
id: com.example.plugin
version: 1.2.0
build_number: 7
plugins:
  github.com/nsgo-dev/nsgo/tsx/cmd/nsgo-tsx:
    capabilities:
      network:
        http:
          - host: api.example.com
            methods: [GET]
            path_prefixes: [/v1]
      open_url: true
      host: [search]
`,
		"App.tsx": "import { mount, Text } from \"nsgo\";\nmount(() => <Text>plugin</Text>);",
	})
	extra := []byte(`{"permissions":["read"]}`)
	extraPath := at("manifest.json")
	if err := os.WriteFile(extraPath, extra, 0o644); err != nil {
		t.Fatal(err)
	}

	out := at("plugin.nsgopkg")
	t.Setenv("NSGO_RELEASE_KEY", secret["release"])
	signing := publishOptions{cert: at("release.cert")}
	tooNew := signing
	tooNew.minRuntime, tooNew.out = "9.0.0", out
	if err := publish(tooNew, app); err == nil {
		t.Fatal("published for a newer runtime")
	}
	missing := signing
	missing.extra, missing.out = at("missing.json"), out
	if err := publish(missing, app); err == nil {
		t.Fatal("published without the -extra file")
	}
	signing.extra, signing.out = extraPath, out
	if err := publish(signing, app); err != nil {
		t.Fatal(err)
	}
	resign := signing
	resign.out = at("again.nsgopkg")
	if err := publish(resign, out); err == nil {
		t.Fatal("signed a package again with -extra")
	}
	data, _ := os.ReadFile(out)
	info, err := pkg.Inspect(data)
	if err != nil {
		t.Fatal(err)
	}
	if info.App != (pkg.App{ID: "com.example.plugin", Name: "Plugin", Version: "1.2.0", Build: 7}) {
		t.Fatalf("got %+v", info.App)
	}
	if string(info.Extra) != string(extra) {
		t.Fatalf("extra = %q, want %q", info.Extra, extra)
	}
	c := info.Capabilities
	if !c.Allows("network", "https://api.example.com/v1/x", "GET") || c.Allows("network", "https://api.example.com/v2", "GET") ||
		!c.Allows("openUrl", "mailto:a@b.c", "") || !c.Allows("host", "search", "") || c.Clipboard {
		t.Fatalf("capabilities %+v", c)
	}
	if err := verifyPackage(verifyOptions{roots: public["root"]}, out); err != nil {
		t.Fatal(err)
	}
	if err := verifyPackage(verifyOptions{}, out); err != nil {
		t.Fatal(err)
	}
	if err := verifyPackage(verifyOptions{roots: public["platform-root"]}, out); !errors.Is(err, pkg.ErrUntrusted) {
		t.Fatalf("another root: got %v", err)
	}

	if err := revoke(revokeOptions{sequence: 1, packages: out, out: at("revoked.json")}); err != nil {
		t.Fatal(err)
	}
	if err := verifyPackage(verifyOptions{roots: public["root"], revocations: at("revoked.json")}, out); !errors.Is(err, pkg.ErrRevoked) {
		t.Fatalf("a revoked package: got %v", err)
	}
	if err := revoke(revokeOptions{sequence: 2, days: -1, out: at("expiring.json")}); err == nil {
		t.Fatal("signed a list with -days -1")
	}
	if err := revoke(revokeOptions{sequence: 2, days: 7, out: at("expiring.json")}); err != nil {
		t.Fatal(err)
	}
	if list, err := readRevocations(at("expiring.json")); err != nil {
		t.Fatal(err)
	} else if info, err := list.Info(); err != nil || info.NotAfter.Sub(time.Now().AddDate(0, 0, 7)).Abs() > time.Minute {
		t.Fatalf("a list for 7 days: %+v, %v", info, err)
	}
	if err := verifyPackage(verifyOptions{roots: public["root"], revocations: at("revoked.json") + "," + at("expiring.json")}, out); err != nil {
		t.Fatalf("the root's newer list, which revokes nothing: %v", err)
	}

	t.Setenv("NSGO_ROOT_KEY", secret["platform-root"])
	if err := certify(certifyOptions{key: public["platform"], apps: "*", days: 1, out: at("platform.cert")}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NSGO_RELEASE_KEY", secret["platform"])
	if err := publish(publishOptions{cert: at("platform.cert")}, out); err == nil {
		t.Fatal("signed a package again without -out")
	}
	again := at("plugin-platform.nsgopkg")
	if err := publish(publishOptions{cert: at("platform.cert"), out: again}, out); err != nil {
		t.Fatal(err)
	}
	if err := verifyPackage(verifyOptions{roots: public["platform-root"]}, again); err != nil {
		t.Fatal(err)
	}
}

// TestSignsTheExamplePackages signs examples/plugins' packages again as its main.go says to, through the commands nsgo tsx runs: they hold the apps and capabilities of those it ships, verify, and are refused once revoked.
func TestSignsTheExamplePackages(t *testing.T) {
	examples, err := filepath.Abs(filepath.Join("..", "..", "..", "examples", "plugins"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	at := func(name string) string { return filepath.Join(dir, name) }
	secret, public := keys(t, "root", "release")
	t.Setenv("NSGO_ROOT_KEY", secret["root"])
	if code, _, errOut := run(t, "certify", "-key", public["release"], "-apps", "dev.oneo.nsgo.plugins.*", "-out", at("release.cert")); code != 0 {
		t.Fatalf("certify: %s", errOut)
	}
	t.Setenv("NSGO_RELEASE_KEY", secret["release"])
	for _, c := range []struct{ app, entry, shipped string }{
		{"plugin", "", "greeter.nsgopkg"},
		{"search", "App.ts", "search.nsgopkg"},
	} {
		out := at(c.shipped)
		args := []string{"publish", "-cert", at("release.cert"), "-out", out}
		if c.entry != "" {
			args = append(args, "-entry", c.entry)
		}
		if code, _, errOut := run(t, append(args, filepath.Join(examples, c.app))...); code != 0 {
			t.Fatalf("publish %s: %s", c.app, errOut)
		}
		signed, shipped := inspect(t, out), inspect(t, filepath.Join(examples, c.shipped))
		if signed.App != shipped.App || !reflect.DeepEqual(signed.Capabilities, shipped.Capabilities) {
			t.Errorf("%s: signed %+v with %+v, ships %+v with %+v", c.app, signed.App, signed.Capabilities, shipped.App, shipped.Capabilities)
		}
		code, _, errOut := run(t, "verify", "-root", public["root"], out)
		if code != 0 || !strings.Contains(errOut, "verified, signed by key") {
			t.Fatalf("verify %s: %d, %s", c.app, code, errOut)
		}
	}
	if !strings.Contains(verifyOutput(t, public["root"], at("greeter.nsgopkg")), "may reach host: greet") {
		t.Error("verify leaves out the greeter's capabilities")
	}
	if code, _, errOut := run(t, "revoke", "-sequence", "1", "-packages", at("greeter.nsgopkg"), "-out", at("revoked.json")); code != 0 {
		t.Fatalf("revoke: %s", errOut)
	}
	code, _, errOut := run(t, "verify", "-root", public["root"], "-revocations", at("revoked.json"), at("greeter.nsgopkg"))
	if code != 1 || !strings.Contains(errOut, "revoked") {
		t.Fatalf("a revoked package: %d, %s", code, errOut)
	}
	if code, _, errOut := run(t, "verify", "-root", public["root"], "-revocations", at("revoked.json"), at("search.nsgopkg")); code != 0 {
		t.Fatalf("a package the list leaves out: %s", errOut)
	}
}

func inspect(t *testing.T, path string) *pkg.Info {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := pkg.Inspect(data)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func verifyOutput(t *testing.T, root, path string) string {
	t.Helper()
	code, _, errOut := run(t, "verify", "-root", root, path)
	if code != 0 {
		t.Fatalf("verify: %s", errOut)
	}
	return errOut
}
