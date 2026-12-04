// Command nsgo develops and builds NSGo apps.
//
//	nsgo init  [-template go|module[@version][#name]] [-name N] [-module M] [-list] [dir]
//	                                                      write a new app
//	nsgo dev   [-target T] [-hot-reload=false] [-trace] [-automation] [-plugin P.S=V] [-preview PKG] [flags] [dir]
//	                                                      run the app and rebuild it on changes
//	nsgo mcp   [dev flags] [dir]                         serve MCP on standard input and output to drive the
//	                                                      app nsgo dev -automation runs, started if none does
//	nsgo build [-target all|T,...] [flags] [dir]         build packages for nsgo.yaml's targets or all platforms
//	nsgo fetch -target T,...                            list pinned packaging downloads for the targets
//	nsgo test  [-run R] [-bench R] [-failfast] [-junit F] [-trace] [-target T [-fps]] [packages... | dir | entry] [-- go test flags]
//	                                                      run the packages' or app's tests or benchmarks, or a
//	                                                      plugin's entry with the steps of standard input,
//	                                                      headless or on a platform
//	nsgo check [-target T] [-jobs N] [dir]               vet the app and run its plugins' checks
//	nsgo i18n  [-source L] [dir]                         check catalogs and write their Go code
//	nsgo add    [-dry-run] [-y] [-diff] [-dir D] [-tests=false] name|@registry/name|module[@version][#component] ...
//	                                                      go get libraries or copy declared components once
//	                                                      their plan is shown and confirmed, never moving NSGo
//	                                                      off its releases; -list [@registry] [words...] lists
//	                                                      NSGo's index and configured registries
//	nsgo diff   [-stat] [-exit-code] [name | dir][@version]
//	                                                      show what the app changed in a copied component,
//	                                                      what another version would change, or list copies
//	nsgo remove [-dry-run] [-y] name|@registry/name|module ...
//	                                                      drop libraries the module no longer imports,
//	                                                      through a go mod tidy shown and confirmed first
//	nsgo version                                         print which nsgo runs
//	nsgo doctor                                          show which targets this machine builds and runs
//	nsgo keygen                                          print a key pair for updates or signed packages
//	nsgo certify -key P -apps A [-days N] [-out F]       certify a release key for apps
//	nsgo publish itch -target web,macos_arm64 [dir]
//	                                                      upload built packages to itch.io
//	nsgo publish miniprogram -target minigame_wechat|minigame_douyin|miniprogram_wechat|miniprogram_douyin [-version V] [-desc D] [-preview qr.png | -check] [dir | built project]
//	                                                      preview or upload a built mini game or mini program with WeChat's or Douyin's tool
//	nsgo publish -cert C [-entry E] [-min-runtime V] [-out F] [dir | package]
//	                                                      compile a TSX app into a signed package, or sign one again
//	nsgo publish ios|macos <file>
//	                                                      upload a signed IPA or PKG to App Store Connect
//	nsgo publish -store appstore|play|all [-listings DIR] [-dry-run] [-platform P] [-version V] [-track T] [-version-code N] [dir]
//	                                                      validate and upload store listings from YAML and Markdown files
//	nsgo publish -target android -track TRACK [-rollout FRACTION] [-release-name NAME] [-in-app-update-priority N] [-listings DIR] [dir | bundle.aab]
//	                                                      upload an Android App Bundle and commit a Play track release
//	nsgo publish -target android -track TRACK -rollout-action increase|halt|resume|complete [-rollout FRACTION] [dir]
//	                                                      change a staged release without uploading
//	nsgo verify  [-root P,... [-revocations F,...]] package
//	                                                      check a package and print what it holds
//	nsgo revoke  -sequence N [-days N] [-keys IDs] [-packages H,...] -out F
//	                                                      sign a revocation list
//	nsgo X [args]                                        run an extension: the module's go.mod tool X with
//	                                                      go tool, else nsgo-X on PATH
//
// In a module whose go.mod pins nsgo as a tool at another version, nsgo first runs that one, go tool nsgo, with the same arguments; NSGO_NO_DELEGATE=1 turns that off.
//
// dir is the app's directory, holding nsgo.yaml and its main package; it
// defaults to the current directory, and may end in /..., as go's
// patterns do. check also takes a directory without nsgo.yaml, such as a
// library or a module's root, and vets every package under it. Headless,
// test takes Go package patterns relative to the working directory (a
// directory names its own package, /... its tree, none tests ./...); a
// single app directory (with nsgo.yaml), a directory in another Go
// module, a plugin's entry, or a -target run takes that directory or entry.
// Flags replace the nsgo.yaml values they name; -h lists them.
//
// The tools nsgo.yaml's plugins enables, which go.mod declares, join build, dev, check and test (package toolplugin), as TSX's does.
//
// Put flags before the path or package patterns. Headless, test forwards go test flags after them, -run, -timeout, -bench, -failfast and -trace there included; a target run accepts only -short, -count, -cpu, -parallel, -failfast and -fullpath there.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
)

func main() {
	// go test runs nsgo test's js/wasm binaries through this, in the package's directory, before any module could have nsgo delegate.
	if len(os.Args) > 1 && os.Args[1] == wasmExecCommand {
		os.Exit(runWasmExec(os.Args[2:]))
	}
	if code, delegated := delegate(context.Background(), os.Args[1:]); delegated {
		os.Exit(code)
	}
	if len(os.Args) < 2 {
		usage()
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch cmd, args := os.Args[1], os.Args[2:]; cmd {
	case "dev":
		fs := flag.NewFlagSet("dev", flag.ExitOnError)
		f := bindDevFlags(fs)
		preview := fs.String("preview", "", "preview an importable Go component package from this `directory`")
		if err = parseCommand(fs, args, 1); err != nil {
			break
		}
		if *preview != "" {
			err = devPreview(ctx, f, *preview, fs.Arg(0))
			break
		}
		var p *project
		if p, err = load(fs.Arg(0)); err == nil {
			f.apply(p)
			err = dev(ctx, p, f.options())
		}
	case "mcp":
		fs := flag.NewFlagSet("mcp", flag.ExitOnError)
		f := bindDevFlags(fs)
		if err = parseCommand(fs, args, 1); err != nil {
			break
		}
		var p *project
		if p, err = load(fs.Arg(0)); err == nil {
			f.apply(p)
			err = serveMCP(ctx, p, args)
		}
	case "init":
		fs := flag.NewFlagSet("init", flag.ExitOnError)
		name := fs.String("name", "", "the app's name (default: the directory's)")
		module := fs.String("module", "", "write a go.mod for this module path (default outside a module: the app's slug)")
		kind := fs.String("template", "go", "the app to write: go, an NSGo Game template such as platformer2d, or a module path with optional @version and #name, such as github.com/nsgo-dev/nsgo#tsx for a TSX app; also the first of two arguments")
		list := fs.Bool("list", false, "list available templates")
		if err = parseCommand(fs, args, 2); err != nil {
			break
		}
		if *list {
			if fs.NArg() > 0 || *name != "" || *module != "" {
				err = errors.New("init: -list takes only -template")
				break
			}
			err = listInitTemplates(ctx, os.Stdout, *kind)
			break
		}
		// One argument is the directory; two are the template and the directory.
		dir := fs.Arg(0)
		if fs.NArg() == 2 {
			templateSet := false
			fs.Visit(func(f *flag.Flag) { templateSet = templateSet || f.Name == "template" })
			if templateSet {
				err = errors.New("init: name the template as the first argument or with -template, not both")
				break
			}
			*kind, dir = fs.Arg(0), fs.Arg(1)
		}
		if dir == "" {
			dir = "."
		}
		err = initApp(ctx, dir, *name, *module, *kind)
	case "build":
		fs := flag.NewFlagSet("build", flag.ExitOnError)
		f := bindBuildFlags(fs)
		if err = parseCommand(fs, args, 1); err != nil {
			break
		}
		var p *project
		if p, err = load(fs.Arg(0)); err == nil {
			f.apply(p)
			err = buildAll(ctx, p)
		}
	case "fetch":
		fs := flag.NewFlagSet("fetch", flag.ExitOnError)
		target := fs.String("target", "", "list pinned packaging downloads for these comma-separated `targets`")
		if err = parseCommand(fs, args, 0); err == nil {
			err = listPackagingPins(os.Stdout, *target)
		}
	case "test":
		o := testOptions{}
		fs := testFlagSet(&o)
		if err = parseCommand(fs, args, -1); err != nil {
			break
		}
		paths, forwarded := splitTestArgs(fs.Args())
		o.args = forwarded
		// A headless run takes Go package patterns relative to cwd, so a shard
		// of the suite names exactly the packages it tests; a -target run, an
		// app directory, another Go module's directory, or a plugin's entry,
		// such as a TSX app's App.tsx, loads that directory or entry whole.
		dir := ""
		switch {
		case len(paths) == 0:
		case len(paths) == 1 && (o.target != "" || testsOwnDir(paths[0])):
			dir = paths[0]
		default:
			o.patterns = paths
		}
		var p *project
		if p, err = loadForTest(dir, os.Stdin); err == nil {
			err = runTests(ctx, p, o)
		}
	case "check":
		fs := flag.NewFlagSet("check", flag.ExitOnError)
		target := fs.String("target", "", "vet for these comma-separated `targets` instead of the host (all for available Go/Xcode targets; a bare OS such as windows vets both its architectures)")
		jobs := fs.Int("jobs", 0, "vet up to `n` targets at once, each go vet with n compile workers (default: one target at a time, with go's own default)")
		if err = parseCommand(fs, args, 1); err != nil {
			break
		}
		var p *project
		if p, err = loadOrDir(treeOf(fs.Arg(0))); err == nil {
			err = check(ctx, p, *target, *jobs)
		}
	case "i18n":
		fs := flag.NewFlagSet("i18n", flag.ExitOnError)
		source := fs.String("source", "", "the `language` a library's catalogs are written in (default: as their code says, else en)")
		if err = parseCommand(fs, args, 1); err != nil {
			break
		}
		dir := fs.Arg(0)
		if dir == "" {
			dir = "."
		}
		if _, statErr := os.Stat(filepath.Join(dir, "nsgo.yaml")); statErr == nil {
			var p *project
			if p, err = load(dir); err == nil {
				err = p.prepareCatalogs(ctx, false, ".")
			}
		} else {
			err = generateCatalog(ctx, dir, *source)
		}
	case "add":
		fs := flag.NewFlagSet("add", flag.ExitOnError)
		var o addOptions
		fs.BoolVar(&o.dryRun, "dry-run", false, "print the plan and write nothing")
		fs.BoolVar(&o.yes, "y", false, "apply the plan without asking")
		fs.BoolVar(&o.list, "list", false, "list libraries and components from NSGo's index and configured registries, filtered by optional @registry or words")
		fs.BoolVar(&o.diff, "diff", false, "print every copied component file in full")
		fs.StringVar(&o.dir, "dir", "", "destination `directory` for the copied component, ending in its package name")
		tests := fs.Bool("tests", true, "copy a component's _test.go files and testdata/")
		if err = fs.Parse(args); err != nil {
			break
		}
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "tests" {
				o.testsSet = true
			}
		})
		o.skipTests = !*tests
		var ask func(context.Context) (bool, error)
		if stdinIsTerminal() {
			ask = askToApply
		}
		err = addModules(ctx, o, fs.Args(), os.Stdout, ask)
		// An interrupt fails add, which says what it left of go.mod and go.sum, rather than ending quietly with status 0 as the other commands do: the status tells a script whether the files were written.
		if err != nil && ctx.Err() != nil {
			report(err)
			os.Exit(130)
		}
	case "diff":
		fs := flag.NewFlagSet("diff", flag.ExitOnError)
		var o diffOptions
		fs.BoolVar(&o.stat, "stat", false, "print changed lines per file")
		fs.BoolVar(&o.exitCode, "exit-code", false, "exit with status 1 when there are differences")
		if err = parseCommand(fs, args, 1); err != nil {
			break
		}
		var changed bool
		changed, err = diffCommand(ctx, o, fs.Arg(0), os.Stdout, os.Stderr)
		if err == nil && o.exitCode && changed {
			os.Exit(1)
		}
	case "remove":
		fs := flag.NewFlagSet("remove", flag.ExitOnError)
		var o removeOptions
		fs.BoolVar(&o.dryRun, "dry-run", false, "print the plan and write nothing")
		fs.BoolVar(&o.yes, "y", false, "apply the plan without asking")
		if err = fs.Parse(args); err != nil {
			break
		}
		var ask func(context.Context) (bool, error)
		if stdinIsTerminal() {
			ask = askToApplyRemove
		}
		err = removeModules(ctx, o, fs.Args(), os.Stdout, ask)
		// An interrupt fails remove, which says what it left of go.mod and go.sum, rather than ending quietly with status 0 as the other commands do: the status tells a script whether the files were written.
		if err != nil && ctx.Err() != nil {
			report(err)
			os.Exit(130)
		}
	case "version":
		fs := flag.NewFlagSet("version", flag.ExitOnError)
		if err = parseCommand(fs, args, 0); err != nil {
			break
		}
		printVersion(ctx)
	case "doctor":
		fs := flag.NewFlagSet("doctor", flag.ExitOnError)
		if err = parseCommand(fs, args, 0); err != nil {
			break
		}
		err = doctor(ctx)
	case "keygen":
		fs := flag.NewFlagSet("keygen", flag.ExitOnError)
		if err = parseCommand(fs, args, 0); err != nil {
			break
		}
		err = keygen()
	case "certify":
		fs := flag.NewFlagSet("certify", flag.ExitOnError)
		var o certifyOptions
		fs.StringVar(&o.key, "key", "", "the release key's public `key`, as nsgo keygen prints it; the root's secret key is NSGO_ROOT_KEY's")
		fs.StringVar(&o.apps, "apps", "", "the comma-separated app `IDs` it may sign: *, com.example.* or an ID")
		fs.IntVar(&o.days, "days", 365, "how many `days` from now it may sign")
		fs.StringVar(&o.out, "out", "", "the certificate's `file` (default: release.cert)")
		if err = parseCommand(fs, args, 0); err != nil {
			break
		}
		err = certify(o)
	case "publish":
		if len(args) > 0 && args[0] == "itch" {
			err = publishItch(ctx, args[1:])
			break
		}
		if len(args) > 0 && args[0] == "miniprogram" {
			err = publishMiniProgram(ctx, args[1:])
			break
		}
		if len(args) > 0 && (args[0] == "ios" || args[0] == "macos") {
			err = publishApple(ctx, args[0], args[1:])
			break
		}
		fs := flag.NewFlagSet("publish", flag.ExitOnError)
		var o publishOptions
		target := fs.String("target", "", "publish an Android App Bundle to Google Play with `android`")
		fs.StringVar(&o.cert, "cert", "", "the release key's certificate `file`; its secret key is NSGO_RELEASE_KEY's")
		fs.StringVar(&o.entry, "entry", "", "the TSX `entry` to compile (default: the one the main package runs, else App.tsx)")
		fs.StringVar(&o.minRuntime, "min-runtime", "", "the oldest runtime `version` the package runs on (default: this tool's)")
		fs.StringVar(&o.extra, "extra", "", "opaque metadata `file` to sign into the package")
		fs.StringVar(&o.out, "out", "", "the package's `file` (default: build.output's <name>-<version>.nsgopkg)")
		fs.StringVar(&o.store, "store", "", "upload store listings to comma-separated `stores`: appstore, play or all")
		fs.StringVar(&o.listings, "listings", "", "the store listings `directory` holding listing.yaml and locale subdirectories (default: nsgo.yaml's store.dir, else store)")
		fs.BoolVar(&o.dryRun, "dry-run", false, "parse and validate store listings without uploading")
		fs.StringVar(&o.platform, "platform", "", "the App Store Connect `platform`: ios, macos, tvos or visionos (default: listing.yaml's app_store.platform, else ios)")
		fs.StringVar(&o.version, "version", "", "the App Store Connect app `version` string (default: listing.yaml's app_store.version, else nsgo.yaml's version)")
		var play playPublishOptions
		fs.StringVar(&o.track, "track", "", "the Google Play `track`: with -target android, the track to publish to or manage; with -store, the track to update release notes on (default: listing.yaml's google_play.track)")
		fs.Func("rollout", "staged rollout `fraction`, strictly between 0 and 1 (e.g. 0.1); required for rollout increase", func(s string) error {
			f, err := strconv.ParseFloat(s, 64)
			if err == nil {
				play.fraction = &f
			}
			return err
		})
		fs.StringVar(&play.action, "rollout-action", "", "change the track's staged release: `increase|halt|resume|complete` (no bundle upload)")
		fs.StringVar(&play.name, "release-name", "", "Google Play release `name` for a new bundle")
		fs.Func("in-app-update-priority", "Google Play in-app update `priority` for a new bundle, 0–5", func(s string) error {
			n, err := strconv.Atoi(s)
			if err == nil {
				play.priority = &n
			}
			return err
		})
		fs.Func("version-code", "Google Play release `version code` to update notes on with -store play; required when the track has multiple releases", func(s string) error {
			n, err := strconv.ParseInt(s, 10, 64)
			if err != nil || n <= 0 {
				return errors.New("version code must be a positive integer")
			}
			o.playRelease.versionCode = strconv.FormatInt(n, 10)
			return nil
		})
		fs.BoolVar(&o.playRelease.changesNotSentForReview, "changes-not-sent-for-review", false, "commit Google Play changes without submitting them for review")
		if err = parseCommand(fs, args, 1); err != nil {
			break
		}
		switch *target {
		case "android":
			rest := o
			rest.track, rest.listings = "", ""
			rest.playRelease.changesNotSentForReview = false
			if rest != (publishOptions{}) {
				err = errors.New("publish: -target android takes -track, Google Play release flags and an App Bundle or project directory")
				break
			}
			play.track, play.listings = o.track, o.listings
			play.changesNotSentForReview = o.playRelease.changesNotSentForReview
			err = publishPlay(ctx, play, fs.Arg(0))
		case "":
			if play != (playPublishOptions{}) {
				err = errors.New("publish: -rollout, -rollout-action, -release-name and -in-app-update-priority require -target android")
				break
			}
			err = publishWithContext(ctx, o, fs.Arg(0))
		default:
			err = fmt.Errorf("publish: unknown target %q", *target)
		}
	case "verify":
		fs := flag.NewFlagSet("verify", flag.ExitOnError)
		var o verifyOptions
		fs.StringVar(&o.roots, "root", "", "the comma-separated public `keys` of the roots to trust (default: check the package against itself)")
		fs.StringVar(&o.revocations, "revocations", "", "the comma-separated revocation list `files`, a root's newest each, to check it against")
		if err = parseCommand(fs, args, 1); err != nil {
			break
		}
		if fs.NArg() != 1 {
			usage()
		}
		err = verifyPackage(o, fs.Arg(0))
	case "revoke":
		fs := flag.NewFlagSet("revoke", flag.ExitOnError)
		var o revokeOptions
		fs.Uint64Var(&o.sequence, "sequence", 0, "the list's `number`, above the root's last one's; the root's secret key is NSGO_ROOT_KEY's")
		fs.IntVar(&o.days, "days", 0, "how many `days` from now the list lasts, which hosts may require a newer one by (default: it never expires)")
		fs.StringVar(&o.keys, "keys", "", "the comma-separated `IDs` of the release keys to revoke")
		fs.StringVar(&o.packages, "packages", "", "the comma-separated packages to revoke, by `SHA-256` or file")
		fs.StringVar(&o.out, "out", "", "the list's `file`")
		if err = parseCommand(fs, args, 0); err != nil {
			break
		}
		err = revoke(o)
	default:
		var code int
		var found bool
		if code, found, err = runExtension(ctx, cmd, args); found && err == nil {
			os.Exit(code)
		}
		if err == nil {
			usage()
		}
	}
	if err != nil && ctx.Err() == nil {
		report(err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  nsgo init  [-template go|module[@version][#name]] [-name N] [-module M] [-list] [dir]
  nsgo dev   [-target native|web|ios|ios_simulator|tvos|tvos_simulator|android] [-android-host] [-hot-reload=false] [-release] [-trace] [-profile cpu|heap|trace] [-automation] [-fps] [-lang L] [-device D] [-port N] [-open=false] [dir]
  nsgo mcp   [dev flags] [dir]
  nsgo build [-target all|macos_arm64,windows_x64,linux_x64,ios,web,...] [-output DIR] [-open] [-fps] [-run [-device D]] [dir]
  nsgo fetch -target all|T,...
  nsgo test  [-run REGEXP] [-bench REGEXP] [-failfast] [-junit FILE] [-trace] [-target macos|windows|linux|web|ios_simulator|tvos_simulator|android [-fps]] [packages... | dir | entry < steps] [-- go test flags]
  nsgo check [-target all|macos_arm64,windows_x64,linux_x64,ios,web,...] [dir]
  nsgo i18n  [-source L] [dir]
  nsgo add    [-dry-run] [-y] [-diff] [-dir D] [-tests=false] name|@registry/name|module[@version][#component] ...
  nsgo add    -list [@registry] [words...]
  nsgo diff   [-stat] [-exit-code] [name | dir][@version]
  nsgo remove [-dry-run] [-y] name|@registry/name|module ...
  nsgo doctor
  nsgo version
  nsgo keygen
  nsgo certify -key P -apps A [-days N] [-out F]
  nsgo publish itch -target web,macos_arm64 [dir]
  nsgo publish miniprogram -target minigame_wechat|minigame_douyin|miniprogram_wechat|miniprogram_douyin [-version V] [-desc D] [-preview qr.png | -check] [dir | built project]
  nsgo publish -cert C [-entry E] [-min-runtime V] [-extra F] [-out F] [dir | package]
  nsgo publish -store appstore|play|all [-listings DIR] [-dry-run] [-platform P] [-version V] [-track T] [-version-code N] [dir]
  nsgo publish ios|macos <file>
  nsgo publish -target android -track TRACK [-rollout FRACTION] [-release-name NAME] [-in-app-update-priority N] [-listings DIR] [dir | bundle.aab]
  nsgo publish -target android -track TRACK -rollout-action increase|halt|resume|complete [-rollout FRACTION] [dir]
  Google Play commits also take -changes-not-sent-for-review.
  nsgo verify  [-root P,... [-revocations F,...]] package
  nsgo revoke  -sequence N [-days N] [-keys IDs] [-packages H,...] -out F

dev and build take -name, -id and -version, which replace nsgo.yaml's
values, and -plugin name.setting=value, which sets a plugin's, and -h
lists every flag. Put NSGo flags before the path or
package patterns. After --, headless tests accept go test flags; target
tests accept -short, -count, -cpu, -parallel, -failfast and -fullpath.

add is go get after a plan: it shows what go.mod and go.sum would
get, refuses to move NSGo off its releases, and asks before writing;
remove refuses libraries the module still imports and plans go mod tidy
on copies of go.mod and go.sum without lowering another module. In both,
-y applies without asking, and without a terminal nothing is written
unless -y is given. A module that pins an nsgo from before add or remove
is told which release to get instead.

Any other command X runs the module's go.mod tool X with go tool, else
nsgo-X on PATH. In a module that pins nsgo at another version, its own
nsgo runs instead.`)
	if found := listExtensions(context.Background()); len(found) > 0 {
		width := 0
		for _, ext := range found {
			width = max(width, len(ext.Name))
		}
		fmt.Fprintln(os.Stderr, "\nextensions:")
		for _, ext := range found {
			fmt.Fprintf(os.Stderr, "  nsgo %-*s  %s\n", width, ext.Name, ext.source())
		}
	}
	os.Exit(2)
}
