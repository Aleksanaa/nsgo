package main

import (
	"cmp"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/project"
	"github.com/nsgo-dev/nsgo/tsx/bundler"
	"github.com/nsgo-dev/nsgo/tsx/pkg"
)

// Signed packages (tsx/pkg), as nsgo tsx's commands: keygen prints keys, certify has a root certify a release key, publish compiles an app and signs it, or signs a package again, verify checks one and revoke has a root sign a revocation list. Secret keys come from the environment alone, never a file or a flag: NSGO_ROOT_KEY for a root's, NSGO_RELEASE_KEY for a release key's.

// packageExt is a package's file extension.
const packageExt = ".nsgopkg"

// stdout and stderr are where the commands print, which tests replace.
var (
	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
)

const usage = `usage:
  nsgo tsx keygen
  nsgo tsx certify -key P -apps A [-days N] [-out F]
  nsgo tsx publish -cert C [-entry E] [-min-runtime V] [-extra F] [-out F] [dir | package]
  nsgo tsx verify  [-root P,... [-revocations F,...]] package
  nsgo tsx revoke  -sequence N [-days N] [-keys IDs] [-packages H,...] -out F

nsgo runs this plugin for build, dev, check and test once go.mod declares it
(go get -tool github.com/nsgo-dev/nsgo/tsx/cmd/nsgo-tsx) and nsgo.yaml
enables it under plugins.`

// command runs the command args name and returns the exit status.
func command(args []string) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "-help" || args[0] == "--help" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	name, args := args[0], args[1:]
	fs := flag.NewFlagSet("nsgo tsx "+name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var run func() error
	switch name {
	case "keygen":
		run = func() error { return positional(fs, 0, 0, keygen) }
	case "certify":
		var o certifyOptions
		fs.StringVar(&o.key, "key", "", "the release key's public `key`, as nsgo tsx keygen prints it; the root's secret key is NSGO_ROOT_KEY's")
		fs.StringVar(&o.apps, "apps", "", "the comma-separated app `IDs` it may sign: *, com.example.* or an ID")
		fs.IntVar(&o.days, "days", 365, "how many `days` from now it may sign")
		fs.StringVar(&o.out, "out", "", "the certificate's `file` (default: release.cert)")
		run = func() error { return positional(fs, 0, 0, func() error { return certify(o) }) }
	case "publish":
		var o publishOptions
		fs.StringVar(&o.cert, "cert", "", "the release key's certificate `file`; its secret key is NSGO_RELEASE_KEY's")
		fs.StringVar(&o.entry, "entry", "", "the TSX `entry` to compile (default: the one the main package runs, else App.tsx)")
		fs.StringVar(&o.minRuntime, "min-runtime", "", "the oldest runtime `version` the package runs on (default: this plugin's)")
		fs.StringVar(&o.extra, "extra", "", "opaque metadata `file` to sign into the package")
		fs.StringVar(&o.out, "out", "", "the package's `file` (default: build.output's <name>-<version>.nsgopkg)")
		run = func() error {
			return positional(fs, 0, 1, func() error { return publish(o, cmp.Or(fs.Arg(0), ".")) })
		}
	case "verify":
		var o verifyOptions
		fs.StringVar(&o.roots, "root", "", "the comma-separated public `keys` of the roots to trust (default: check the package against itself)")
		fs.StringVar(&o.revocations, "revocations", "", "the comma-separated revocation list `files`, a root's newest each, to check it against")
		run = func() error { return positional(fs, 1, 1, func() error { return verifyPackage(o, fs.Arg(0)) }) }
	case "revoke":
		var o revokeOptions
		fs.Uint64Var(&o.sequence, "sequence", 0, "the list's `number`, above the root's last one's; the root's secret key is NSGO_ROOT_KEY's")
		fs.IntVar(&o.days, "days", 0, "how many `days` from now the list lasts, which hosts may require a newer one by (default: it never expires)")
		fs.StringVar(&o.keys, "keys", "", "the comma-separated `IDs` of the release keys to revoke")
		fs.StringVar(&o.packages, "packages", "", "the comma-separated packages to revoke, by `SHA-256` or file")
		fs.StringVar(&o.out, "out", "", "the list's `file`")
		run = func() error { return positional(fs, 0, 0, func() error { return revoke(o) }) }
	default:
		fmt.Fprintf(stderr, "nsgo tsx: no command %s\n\n%s\n", name, usage)
		return 2
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := run(); err != nil {
		fmt.Fprintf(stderr, "error %s: %v\n", name, err)
		return 1
	}
	return 0
}

// positional runs f once fs holds from min to max positional arguments, all after its flags.
func positional(fs *flag.FlagSet, min, max int, f func() error) error {
	for _, a := range fs.Args() {
		if strings.HasPrefix(a, "-") {
			return fmt.Errorf("flags go before the path, not %s after it", a)
		}
	}
	if fs.NArg() < min || fs.NArg() > max {
		if max == 0 {
			return fmt.Errorf("takes no positional arguments, not %q", fs.Arg(0))
		}
		return fmt.Errorf("takes %d to %d arguments after its flags, not %d", min, max, fs.NArg())
	}
	return f()
}

// done, detail and warn print a command's lines as nsgo prints its own.
func done(format string, args ...any)   { fmt.Fprintf(stderr, "✓ "+format+"\n", args...) }
func detail(format string, args ...any) { fmt.Fprintf(stderr, "  "+format+"\n", args...) }
func warn(format string, args ...any)   { fmt.Fprintf(stderr, "warn "+format+"\n", args...) }

// keygen prints a key pair on standard output and writes nothing: the public key for a flag or an app's code, the secret one for the user to keep and set in the environment.
func keygen() error {
	key, err := pkg.GenerateKey()
	if err != nil {
		return err
	}
	pub := key.Public().(ed25519.PublicKey)
	fmt.Fprintf(stdout, "public: %s\nsecret: %s\n", pkg.EncodePublicKey(pub), pkg.EncodeSecretKey(key))
	done("made key %s: keep the secret one out of the repository and give it in NSGO_ROOT_KEY or NSGO_RELEASE_KEY", pkg.KeyID(pub))
	return nil
}

type certifyOptions struct {
	key, apps, out string
	days           int
}

// certify has NSGO_ROOT_KEY's root certify a release key for apps, from now for days.
func certify(o certifyOptions) error {
	if o.key == "" || o.apps == "" {
		return errors.New("-key and -apps are required")
	}
	root, err := envSecretKey("NSGO_ROOT_KEY")
	if err != nil {
		return err
	}
	release, err := pkg.DecodePublicKey(o.key)
	if err != nil {
		return fmt.Errorf("-key: %w", err)
	}
	if o.days <= 0 {
		return errors.New("-days is 1 or more")
	}
	from := time.Now()
	cert, err := pkg.Certify(root, release, splitList(o.apps), from, from.AddDate(0, 0, o.days))
	if err != nil {
		return err
	}
	if o.out == "" {
		o.out = "release.cert"
	}
	if err := writeJSON(o.out, cert); err != nil {
		return err
	}
	done("certified key %s for %s until %s: %s", pkg.KeyID(release), o.apps, from.AddDate(0, 0, o.days).Format(time.DateOnly), rel(o.out))
	return nil
}

type publishOptions struct {
	cert, entry, minRuntime, out, extra string
}

// publish compiles the app in path and signs it with NSGO_RELEASE_KEY's key, as the app of its nsgo.yaml with the capabilities of the plugin's settings there, or signs the package at path again.
func publish(o publishOptions, path string) error {
	if o.cert == "" {
		return errors.New("-cert is required")
	}
	key, err := envSecretKey("NSGO_RELEASE_KEY")
	if err != nil {
		return err
	}
	certData, err := os.ReadFile(o.cert)
	if err != nil {
		return err
	}
	cert, err := pkg.ParseCertificate(certData)
	if err != nil {
		return fmt.Errorf("%s: %w", rel(o.cert), err)
	}
	if strings.HasSuffix(path, packageExt) {
		if o.extra != "" {
			return errors.New("-extra goes with an app's directory; signing a package again keeps its metadata")
		}
		if o.out == "" {
			return errors.New("signing a package again needs -out")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if data, err = pkg.Resign(data, key, cert); err != nil {
			return err
		}
		return writePackage(o.out, data, "signed again")
	}
	cfg, err := project.Load(path)
	if err != nil {
		return err
	}
	s, err := appSettings(cfg)
	if err != nil {
		return err
	}
	entry, err := publishEntry(cfg.Dir, o.entry)
	if err != nil {
		return err
	}
	var extra []byte
	if o.extra != "" {
		if extra, err = os.ReadFile(o.extra); err != nil {
			return fmt.Errorf("-extra: %w", err)
		}
	}
	source, err := bundler.Compile(os.DirFS(cfg.Dir), entry)
	if err != nil {
		return err
	}
	app := pkg.App{ID: cfg.ID, Name: cfg.Name, Version: cfg.Version, Build: uint64(cfg.VersionCode())}
	contents := pkg.Contents{App: app, Source: source, MinRuntime: o.minRuntime, Extra: extra}
	if caps := s.Capabilities.Capabilities; caps != nil {
		contents.Capabilities = *caps
	}
	data, err := pkg.Build(contents, key, cert)
	if err != nil {
		return err
	}
	if o.out == "" {
		o.out = filepath.Join(cfg.Build.Output, fmt.Sprintf("%s-%s%s", cfg.Name, cfg.Version, packageExt))
	}
	return writePackage(o.out, data, fmt.Sprintf("signed %s %s build %d", app.ID, app.Version, app.Build))
}

// publishEntry is the TSX entry to compile: the one given, else the one the main package runs, else App.tsx.
func publishEntry(dir, entry string) (string, error) {
	if entry != "" {
		return entry, nil
	}
	found, err := entries(dir)
	if err != nil {
		return "", err
	}
	switch len(found) {
	case 0:
		if _, err := os.Stat(filepath.Join(dir, "App.tsx")); err != nil {
			return "", errors.New("no TSX entry; name one with -entry")
		}
		return "App.tsx", nil
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("the app runs %s; name one with -entry", strings.Join(found, ", "))
}

func writePackage(out string, data []byte, what string) error {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	done("%s: %s (%s)", what, rel(out), formatSize(int64(len(data))))
	detail("sha256 %s", hex.EncodeToString(sum[:]))
	return nil
}

type verifyOptions struct {
	roots, revocations string
}

// verifyPackage checks the package at path against roots, or only against itself without them, and prints what it says.
func verifyPackage(o verifyOptions, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var info *pkg.Info
	if o.roots == "" {
		if info, err = pkg.Inspect(data); err != nil {
			return err
		}
	} else {
		trust := pkg.NewTrust()
		for _, r := range splitList(o.roots) {
			root, err := pkg.DecodePublicKey(r)
			if err != nil {
				return fmt.Errorf("-root: %w", err)
			}
			trust.AddRoot(root)
		}
		for _, path := range splitList(o.revocations) {
			list, err := readRevocations(path)
			if err != nil {
				return err
			}
			if err := trust.UpdateRevocations(list); err != nil {
				return fmt.Errorf("%s: %w", rel(path), err)
			}
		}
		p, err := trust.Verify(data)
		if err != nil {
			return err
		}
		info = &p.Info
		for _, root := range p.ExpiredRevocations {
			warn("root %s's revocation list has expired", root)
		}
	}
	cert, err := info.Certificate.Info()
	if err != nil {
		return err
	}
	if o.roots == "" {
		done("intact, signed by key %s; its certificate is unchecked without -root", info.KeyID)
	} else {
		done("verified, signed by key %s", info.KeyID)
	}
	detail("app %s %s build %d (%s)", info.App.ID, info.App.Version, info.App.Build, info.App.Name)
	detail("signed %s, for runtime %s or newer", info.CreatedAt.Format(time.DateTime), info.MinRuntime)
	detail("certified by root %s for %s until %s", cert.Signer, strings.Join(cert.Apps, ", "), cert.NotAfter.Format(time.DateOnly))
	detail("sha256 %s", info.SHA256)
	if lines := describeCapabilities(info.Capabilities); len(lines) == 0 {
		detail("capabilities: none")
	} else {
		for _, l := range lines {
			detail("may reach %s", l)
		}
	}
	for _, i := range info.Ignored {
		warn("this runtime leaves out %s", i)
	}
	return nil
}

type revokeOptions struct {
	keys, packages, out string
	sequence            uint64
	days                int
}

// revoke has NSGO_ROOT_KEY's root sign a revocation list of release keys and packages, named by SHA-256 or by file, expiring in days, or never when it is 0.
func revoke(o revokeOptions) error {
	if o.out == "" || o.sequence == 0 {
		return errors.New("-sequence and -out are required")
	}
	if o.days < 0 {
		return errors.New("-days is 0, for a list that never expires, or more")
	}
	var notAfter time.Time
	if o.days > 0 {
		notAfter = time.Now().AddDate(0, 0, o.days)
	}
	root, err := envSecretKey("NSGO_ROOT_KEY")
	if err != nil {
		return err
	}
	var packages []string
	for _, p := range splitList(o.packages) {
		if strings.HasSuffix(p, packageExt) {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			p = hex.EncodeToString(sum[:])
		}
		packages = append(packages, p)
	}
	keys := splitList(o.keys)
	list, err := pkg.Revoke(root, o.sequence, notAfter, keys, packages)
	if err != nil {
		return err
	}
	if err := writeJSON(o.out, list); err != nil {
		return err
	}
	done("revocation list %d of %d keys and %d packages: %s", o.sequence, len(keys), len(packages), rel(o.out))
	if !notAfter.IsZero() {
		detail("expires %s: sign a newer one before then", notAfter.Format(time.DateOnly))
	}
	return nil
}

// envSecretKey is the secret key nsgo tsx keygen printed in the environment variable name.
func envSecretKey(name string) (ed25519.PrivateKey, error) {
	text := os.Getenv(name)
	if text == "" {
		return nil, fmt.Errorf("%s holds no secret key; set it to the secret key nsgo tsx keygen prints", name)
	}
	key, err := pkg.DecodeSecretKey(text)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return key, nil
}

func readRevocations(path string) (*pkg.Revocations, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	list, err := pkg.ParseRevocations(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", rel(path), err)
	}
	return list, nil
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		warn("replacing %s", rel(path))
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// splitList splits a comma-separated flag.
func splitList(s string) []string {
	var out []string
	for f := range strings.SplitSeq(s, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// rel is path relative to the working directory when it is under it.
func rel(path string) string {
	if wd, err := os.Getwd(); err == nil {
		if r, err := filepath.Rel(wd, path); err == nil && !strings.HasPrefix(r, "..") {
			return r
		}
	}
	return path
}

// formatSize is n bytes in B, KB or MB.
func formatSize(n int64) string {
	const k = 1024
	switch {
	case n < k:
		return fmt.Sprintf("%d B", n)
	case n < k*k:
		return fmt.Sprintf("%.1f KB", float64(n)/k)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(k*k))
}
