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
//	nsgo test  [-v] [-run R] [-bench R] [-failfast] [-junit F] [-trace] [-target T [-fps]] [packages... | dir | entry] [-- go test flags]
//	                                                      run the packages' or app's tests or benchmarks, or a
//	                                                      plugin's entry with the steps of standard input,
//	                                                      headless or on a platform
//	nsgo check [-target T] [-jobs N] [dir]               vet the app and run its plugins' checks
//	nsgo i18n  [-source L] [dir]                         check catalogs and write their Go code
//	nsgo shader [-kind auto|kage|wgsl|gpu-wgsl|gpu-kage] [-o file] <file...>
//	                                                      precompile Kage or WGSL shaders to binary IR (.nsgoir)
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
//	nsgo keygen                                          print a key pair for updates
//	nsgo sign  [-target T,...] [-dry-run] [dir]          register Apple bundle IDs and capabilities and fetch App Store certificates and profiles
//	nsgo publish itch -target web,macos_arm64 [dir]
//	                                                      upload built packages to itch.io
//	nsgo publish miniprogram -target minigame_wechat|minigame_douyin|miniprogram_wechat|miniprogram_douyin [-version V] [-desc D] [-preview qr.png | -check] [dir | built project]
//	                                                      preview or upload a built mini game or mini program with WeChat's or Douyin's tool
//	nsgo publish ios|macos <file>
//	                                                      upload a signed IPA or PKG to App Store Connect
//	nsgo publish games [-store appstore|play|all] [-file FILE] [-dry-run] [-game-id ID] [-app-id ID] [dir | file]
//	                                                      validate and sync Game Center and Google Play Games achievements and leaderboards from YAML
//	nsgo publish -store appstore|play|microsoft|all [-listings DIR] [-data-safety FILE] [-dry-run] [-platform P] [-version V] [-track T] [-version-code N] [-flight NAME] [-rollout FRACTION] [dir | package.msix]
//	                                                      validate and upload store listings, or submit an MSIX/MSIXBundle to the Microsoft Store
//	nsgo publish -data-safety FILE [-dry-run] [dir]
//	                                                      validate and upload Google Play's Data safety CSV declaration
//	nsgo publish -store appgallery|xiaomi|oppo|vivo|taptap [-android-channel NAME] [-release-notes FILE] [-listings DIR] [-dry-run] [dir | app.apk]
//	                                                      upload a signed channel APK and release notes to Android stores outside Google Play
//	nsgo publish -store steam [-target T,...] [-branch B] [-live] [-preview] [-dry-run] [-version V] [-output DIR] [-desc D] [dir]
//	                                                      write SteamPipe VDFs and upload built Steam depots through steamcmd
//	nsgo publish -target android -track TRACK [-rollout FRACTION] [-release-name NAME] [-in-app-update-priority N] [-listings DIR] [-data-safety FILE] [-dry-run] [dir | bundle.aab]
//	                                                      upload an Android App Bundle and commit a Play track release (creating declared closed tracks and syncing testers)
//	nsgo publish -target android -track TRACK -rollout-action increase|halt|resume|complete [-rollout FRACTION] [-dry-run] [dir]
//	                                                      change a staged release without uploading
//	nsgo publish -target android -internal-sharing [-json] [-dry-run] [dir | bundle.aab]
//	                                                      upload an Android App Bundle to Google Play Internal App Sharing and print its download URL
//	nsgo publish preflight [manifest|permissions|signing] [-json] [-scanners NAMES] [-fail-on LEVEL] [-previous FILE] [-target-sdk N] [dir | bundle.aab]
//	                                                      run Google Play preflight checks on an App Bundle offline (or compare Play signing keys)
//	nsgo publish promote -from TRACK -to TRACK [-rollout FRACTION] [-replace-staged] [-listings DIR] [-dry-run] [dir]
//	                                                      promote an existing Google Play release between tracks without uploading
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
// The tools nsgo.yaml's plugins enables, which go.mod declares, join build, dev, check and test (package toolplugin), as nsgo-tsx's does.
//
// Put flags before the path or package patterns. Headless, test forwards go test flags after them, -v, -run, -timeout, -bench, -failfast and -trace there included; a target run accepts only -short, -count, -cpu, -parallel, -failfast and -fullpath there.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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
		kind := fs.String("template", "go", templateFlagUsage())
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
	case "shader":
		fs := flag.NewFlagSet("shader", flag.ExitOnError)
		kind := fs.String("kind", "auto", "shader kind: auto, kage, wgsl, gpu-wgsl, or gpu-kage")
		out := fs.String("o", "", "output `.nsgoir` file (single input only; default replaces extension with .nsgoir)")
		if err = parseCommand(fs, args, -1); err != nil {
			break
		}
		err = compileShaderCommand(*kind, *out, fs.Args())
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
	case "sign":
		err = runSignCommand(ctx, args)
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
		if len(args) > 0 && args[0] == "games" {
			err = publishGamesCommand(ctx, args[1:])
			break
		}
		if len(args) > 0 && args[0] == "preflight" {
			err = publishPreflight(ctx, args[1:])
			break
		}
		if len(args) > 0 && args[0] == "promote" {
			err = publishPlayPromoteCmd(ctx, args[1:])
			break
		}
		fs := flag.NewFlagSet("publish", flag.ExitOnError)
		var o publishOptions
		target := fs.String("target", "", "publish an Android App Bundle to Google Play with `android`, or comma-separated desktop targets with -store steam")
		fs.StringVar(&o.store, "store", "", "publish to comma-separated `stores`: appstore, play, microsoft or all; appgallery, xiaomi, oppo, vivo or taptap for Android channel APKs; steam for Steam depots")
		fs.StringVar(&o.listings, "listings", "", "the store listings `directory` holding listing.yaml and locale subdirectories (default: nsgo.yaml's store.dir, else store)")
		fs.StringVar(&o.dataSafety, "data-safety", "", "Google Play Data safety CSV `file` exported from Play Console (default: store.data_safety, listing.yaml's google_play.data_safety, or data_safety.csv in the store listings directory)")
		fs.BoolVar(&o.dryRun, "dry-run", false, "validate listings, Google Play publish inputs, Data safety CSV, channel APKs, Microsoft Store diff, or SteamPipe VDFs without uploading or committing")
		fs.StringVar(&o.androidChannel, "android-channel", "", "the android.channels `name` whose APK to upload (default: the store name)")
		fs.StringVar(&o.releaseNotes, "release-notes", "", "a text or Markdown `file` of release notes for Android channel store uploads")
		fs.StringVar(&o.platform, "platform", "", "the App Store Connect `platform`: ios, macos, tvos or visionos (default: listing.yaml's app_store.platform, else ios)")
		fs.StringVar(&o.version, "version", "", "the app `version` string for App Store Connect or Steam depots (default: listing.yaml's app_store.version, else nsgo.yaml's version)")
		fs.StringVar(&o.flight, "flight", "", "the Microsoft Store package `flight` friendly name or ID (with -store microsoft)")
		fs.StringVar(&o.steam.branch, "branch", "", "Steam `branch` to set live with -store steam -live (non-default branches only, such as beta)")
		fs.BoolVar(&o.steam.live, "live", false, "set the uploaded Steam build live on -branch (requires -store steam and a non-default -branch)")
		fs.BoolVar(&o.steam.preview, "preview", false, "run SteamPipe in preview mode (Preview 1) to validate without uploading (requires -store steam)")
		fs.StringVar(&o.steam.output, "output", "", "the build's output `directory` for Steam depots (default: nsgo.yaml's build.output)")
		fs.StringVar(&o.steam.desc, "desc", "", "Steam build `description` (default: \"<name> <version>\")")
		var play playPublishOptions
		var rollout *float64
		fs.StringVar(&o.track, "track", "", "the Google Play `track`: with -target android, the track to publish to or manage; with -store, the track to update release notes on (default: listing.yaml's google_play.track)")
		fs.BoolVar(&play.internalSharing, "internal-sharing", false, "upload an Android App Bundle to Google Play Internal App Sharing without assigning a track")
		fs.BoolVar(&play.jsonOut, "json", false, "print machine-readable JSON output for -internal-sharing")
		fs.Func("rollout", "staged rollout `fraction`, strictly between 0 and 1 (e.g. 0.1 for 10%); for -target android or -store microsoft", func(s string) error {
			f, err := strconv.ParseFloat(s, 64)
			if err == nil {
				rollout = &f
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
		if strings.EqualFold(strings.TrimSpace(o.store), storeTargetSteam) {
			if play != (playPublishOptions{}) || rollout != nil {
				err = errors.New("publish: -store steam takes -target, -output, -version, -desc, -branch, -live, -preview and -dry-run")
				break
			}
			o.target = *target
			err = publishWithContext(ctx, o, fs.Arg(0))
			break
		}
		switch *target {
		case "android":
			rest := o
			rest.track, rest.listings, rest.dataSafety = "", "", ""
			rest.dryRun = false
			rest.playRelease.changesNotSentForReview = false
			if rest != (publishOptions{}) {
				err = errors.New("publish: -target android takes -track or -internal-sharing, Google Play release flags and an App Bundle or project directory")
				break
			}
			play.fraction = rollout
			play.track, play.listings, play.dataSafety = o.track, o.listings, o.dataSafety
			play.dryRun = o.dryRun
			play.changesNotSentForReview = o.playRelease.changesNotSentForReview
			err = publishPlay(ctx, play, fs.Arg(0))
		case "":
			if play != (playPublishOptions{}) {
				err = errors.New("publish: -rollout-action, -release-name, -in-app-update-priority, -internal-sharing and -json require -target android")
				break
			}
			o.rollout = rollout
			err = publishWithContext(ctx, o, fs.Arg(0))
		default:
			err = fmt.Errorf("publish: unknown target %q", *target)
		}
	default:
		var code int
		var found bool
		if code, found, err = runExtension(ctx, cmd, args); found && err == nil {
			os.Exit(code)
		}
		if err == nil && slices.Contains(tsxCommands, cmd) {
			err = fmt.Errorf("%s is nsgo-tsx's command now: run nsgo tsx %s in a module whose go.mod declares github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx as a tool", cmd, cmd)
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

// tsxCommands are the commands nsgo once ran for signed TSX packages, which nsgo-tsx's plugin runs as nsgo tsx's.
var tsxCommands = []string{"certify", "verify", "revoke"}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  nsgo init  [-template go|module[@version][#name]] [-name N] [-module M] [-list] [dir]
  nsgo dev   [-target native|web|ios|ios_simulator|tvos|tvos_simulator|android] [-android-host] [-hot-reload=false] [-release] [-trace] [-profile cpu|heap|trace] [-automation] [-fps] [-lang L] [-device D] [-port N] [-open=false] [dir]
  nsgo mcp   [dev flags] [dir]
  nsgo build [-target all|macos_arm64,windows_x64,linux_x64,ios,web,...] [-output DIR] [-open] [-fps] [-run [-device D]] [dir]
  nsgo fetch -target all|T,...
  nsgo test  [-v] [-run REGEXP] [-bench REGEXP] [-failfast] [-junit FILE] [-trace] [-target macos|windows|linux|web|ios_simulator|tvos_simulator|android [-fps]] [packages... | dir | entry < steps] [-- go test flags]
  nsgo check [-target all|macos_arm64,windows_x64,linux_x64,ios,web,...] [dir]
  nsgo i18n  [-source L] [dir]
  nsgo shader [-kind auto|kage|wgsl|gpu-wgsl|gpu-kage] [-o file] <file...>
  nsgo add    [-dry-run] [-y] [-diff] [-dir D] [-tests=false] name|@registry/name|module[@version][#component] ...
  nsgo add    -list [@registry] [words...]
  nsgo diff   [-stat] [-exit-code] [name | dir][@version]
  nsgo remove [-dry-run] [-y] name|@registry/name|module ...
  nsgo doctor
  nsgo version
  nsgo keygen
  nsgo sign  [-target ios,tvos,watchos,macos] [-dry-run] [dir]
  nsgo publish itch -target web,macos_arm64 [dir]
  nsgo publish miniprogram -target minigame_wechat|minigame_douyin|miniprogram_wechat|miniprogram_douyin [-version V] [-desc D] [-preview qr.png | -check] [dir | built project]
  nsgo publish -store appstore|play|microsoft|all [-listings DIR] [-data-safety FILE] [-dry-run] [-platform P] [-version V] [-track T] [-version-code N] [-flight NAME] [-rollout FRACTION] [dir | package.msix]
  nsgo publish -data-safety FILE [-dry-run] [dir]
  nsgo publish -store appgallery|xiaomi|oppo|vivo|taptap [-android-channel NAME] [-release-notes FILE] [-listings DIR] [-dry-run] [dir | app.apk]
  nsgo publish games [-store appstore|play|all] [-file FILE] [-dry-run] [-game-id ID] [-app-id ID] [dir | file]
  nsgo publish -store steam [-target T,...] [-branch B] [-live] [-preview] [-dry-run] [-version V] [-output DIR] [-desc D] [dir]
  nsgo publish ios|macos <file>
  nsgo publish -target android -track TRACK [-rollout FRACTION] [-release-name NAME] [-in-app-update-priority N] [-listings DIR] [-data-safety FILE] [-dry-run] [dir | bundle.aab]
  nsgo publish -target android -track TRACK -rollout-action increase|halt|resume|complete [-rollout FRACTION] [-dry-run] [dir]
  nsgo publish -target android -internal-sharing [-json] [-dry-run] [dir | bundle.aab]
  nsgo publish preflight [manifest|permissions|signing] [-json] [-scanners NAMES] [-fail-on LEVEL] [-previous FILE] [-target-sdk N] [dir | bundle.aab]
  nsgo publish promote -from TRACK -to TRACK [-rollout FRACTION] [-replace-staged] [-listings DIR] [-dry-run] [dir]
  Google Play commits also take -changes-not-sent-for-review.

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
