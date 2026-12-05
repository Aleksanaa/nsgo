---
title: Setup
description: Install what NSGo needs, create an app and run it on every target.
group: Get started
order: 10
---

## Requirements

- [Go](https://go.dev/dl/) 1.27.4 or later.
- To build for iOS, tvOS and watchOS, a Mac with Xcode. Every other target builds from macOS with Go alone; the x86_64 Android emulator's also needs an Android NDK.
- To run on an iPhone, an Apple ID in Xcode's Accounts and the iPhone trusted, with Developer Mode on.
- To run on Android, `adb` from the Android SDK's platform-tools.
- To run on Windows, Go alone, which also builds the Windows and web packages.
- On Linux, GTK 4.14 or newer, Pango and Cairo. Network images use libsoup 3, web views use WebKitGTK 6.0, and audio and video use GStreamer plug-ins. On systems with AppArmor user namespace restrictions, [WebKitGTK needs a bubblewrap profile](debugging.md#linux-web-views).

## Install nsgo

Install the `nsgo` command once, with Homebrew:

```sh
brew install nsgo-dev/tap/nsgo
```

Or with the install script, which puts it in `~/.local/bin`, or `$NSGO_INSTALL_DIR`, on macOS and Linux; `NSGO_VERSION=vX.Y.Z` picks a release:

```sh
curl -fsSL https://nsgo.dev/install.sh | sh
```

Or with Go, on any system, Windows included:

```sh
go install github.com/nsgo-dev/nsgo/cmd/nsgo@latest
```

`nsgo version` prints the version installed. By default these install the latest official release; to track recent changes with a nightly prerelease (`vX.Y.(Z+1)-nightly.YYYYMMDD`) or try a `main` commit directly, see [Releases](contributing.md#releases).

## Create an app

Let `nsgo` write an app and its module:

```sh
nsgo init -module example.com/hello hello
cd hello
```

`init` writes:

| File | What it is |
| --- | --- |
| `app.go` | The app, a counter: a `Root` component and `main`, which calls `nsgo.Run(Root)` |
| `app_test.go` | A test that presses the button |
| `nsgo.yaml` | The app's name, id, version and targets |
| `.gitignore` | Ignores `.nsgo/` and `dist/`, which `nsgo` writes; a `.gitignore` already in the directory is kept |
| `go.mod` | The module, named by `-module` or else after the directory, requiring the NSGo that ran `init` and running it as a tool |
| `go.sum` | The checksums of what the app needs, which `init` fills with `go mod tidy` |

In a module of your own, `nsgo init` without `-module` writes the app into the current directory, adds NSGo's `require` and `tool` lines to `go.mod` when it lacks them, and has `go get` add the modules a template imports that `go.mod` does not require, such as `server-todolist`'s gin and GORM, without tidying the rest, which may raise versions of modules they share. There `server-todolist`'s `Dockerfile` still builds the server from the app's directory, which has no `go.mod` of its own, so build its image from the module's root instead. A development build of `nsgo`, with no version to require, writes `go.mod` without them and prints the `go get` commands that add them. `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx` writes a TSX app of [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) instead, and `init` adds the plugin it enables to `go.mod`. `nsgo init -template server-todolist` writes a to-do list in Go with a server of its own, from NSGo's module at `init`'s own version (`main` for a development build; `server-todolist@v0.6.0` names another, a tag or a commit, which the app then requires in place of `init`'s own), deployed apart from the app: a [gin](https://gin-gonic.com) API over [GORM](https://gorm.io) and Postgres in `server` and `cmd/server`, the types and limits both sides share in `api`, a `Dockerfile` for the server, a `compose.yaml` that runs it and Postgres, which `nsgo dev` starts beside the app ([services](debugging.md#services)), and tests that run the app against the real API on SQLite in memory. `nsgo dev` needs none of it: under it the app runs the same API in its own process on a SQLite file (`devserver.go`), and `SERVER_URL=http://localhost:8080 nsgo dev` calls a running server instead.

Two arguments are the template and the directory: `nsgo init platformer2d hello` is `nsgo init -template platformer2d hello`. A template name that is neither built in nor a module path, such as `platformer2d`, is the [NSGo Game](https://github.com/nsgo-dev/game) template of that name, the module `github.com/nsgo-dev/game/template/<name>`, with an optional `@version`: `nsgo init platformer2d mygame`.

### The project's NSGo

The `tool` line in `go.mod` pins the project to the version of NSGo it requires; `go get -tool github.com/nsgo-dev/nsgo/cmd/nsgo` writes it into a module that lacks it. Inside the project, an installed `nsgo` at another version runs the pinned one, `go tool nsgo`, with the same arguments, so everyone builds the project with the same NSGo whatever they installed; `nsgo version` says which ran ([The module's nsgo](extensions.md#the-modules-nsgo)). `go tool nsgo` also works on its own, without installing anything, as in CI and for teammates who have not installed `nsgo`:

```sh
go tool nsgo test
```

Add libraries with `nsgo add <module>` rather than `go get`: it shows what `go.mod` and `go.sum` would get before writing them, and never moves the project's NSGo off its releases ([Adding libraries](libraries.md#adding-libraries)).

### Templates from Go modules

Pass the template's module path with an optional `@version` and `#name`. An omitted version resolves to the latest version Go's module proxy can find.

```sh
nsgo init -template example.com/my-template@v1.2.0 -module example.com/hello hello
nsgo init -template 'example.com/my-templates@v1.2.0#platformer' -module example.com/hello hello
nsgo init -template example.com/my-templates -list
```

Publish either a single starter in the module's `template/` directory or several starters under `template/<name>/`, not both: when `template/` is itself a starter, the tool copies it whole, subdirectories included. Select a named starter with `#<name>`, quoting the argument since some shells treat `#` specially. `-list` prints one name per line, or `(default)` for a module whose `template/` is the starter. Include `nsgo.yaml` and `main.go` in each starter. The tool renders both, plus any file ending in `.tmpl`, with Go's `text/template`, and strips `.tmpl` from output names. It copies other files, including binary assets, unchanged.

Templates receive `.Name` (the app's display name), `.ID` (the generated app ID), `.Slug` (the lower-case, hyphenated name) and `.Module` (the value of `-module`; for a template with no `go.mod.tmpl` written into another module without `-module`, the directory's import path in that module, by which its packages import each other; otherwise the slug, where a slug that names a standard library package such as `time` becomes `example.com/<slug>`). A `-module` value that names a standard library package is refused. Ship a `go.mod.tmpl` to declare the generated app's module and dependencies, since Go excludes nested `go.mod` files from module downloads. Without one, the tool writes the same `go.mod` as it does for a built-in template and runs `go mod tidy`, except inside another module without `-module`, where it writes none and completes that module's `go.mod` as described above. Either way it adds NSGo's `require` and `tool` lines the `go.mod` lacks, keeping a version of NSGo the template requires.

## Run it

```sh
nsgo dev
```

`dev` builds the app for this machine and opens it. On each save it rebuilds and restarts the app. A failed build shows over the app, with buttons to copy the error and to build again.

Run it somewhere else with `-target`:

```sh
nsgo dev -target web                # in the browser
nsgo dev -target ios_simulator      # in the iOS simulator
nsgo dev -target tvos_simulator     # in the Apple TV simulator
nsgo dev -target watchos_simulator  # in the Apple Watch simulator
nsgo dev -target android            # on a connected device or emulator
```

`nsgo doctor` lists every target with whether this machine builds it and runs it, and what it lacks for those it cannot, such as Xcode, `adb`, a connected device or GTK.

[Running and debugging](debugging.md) covers devices, tracing updates, the performance monitor and other languages.

## With a coding agent

NSGo's skill teaches coding agents, such as Claude Code, Codex and Cursor, how an NSGo app is written, tested and shipped. Add it to the app's directory, or with `-g` for every project:

```sh
bunx skills add nsgo-dev/nsgo
```

Agents that read the docs themselves start from <https://nsgo.dev/llms.txt>, which lists every page as Markdown at `https://nsgo.dev/docs/<page>.md`; <https://nsgo.dev/llms-full.txt> holds them all. An agent can also use the running app ([Running and debugging](debugging.md#agents)).

## Next

- [Example: A todo app](tutorials/todo.md): state, a list and a test, in about ten minutes.
- [Example: A notes app](tutorials/notes.md): a navigation stack and notes kept on the device.
- [Example: Popular GitHub repositories](tutorials/repos.md): loading from the network with errors and a retry.
