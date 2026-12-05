---
title: Libraries
description: Add and remove Go libraries with nsgo add and nsgo remove.
group: Toolchain
order: 57
---

## Adding libraries

`nsgo add` is `go get` that shows its plan first:

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

The plan shows each module's version, owner and licenses, its native libraries, and the lines `go.mod` and `go.sum` would get:

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- It asks before writing; `-y` applies without asking.
- Short names, such as `media`, come from NSGo's built-in index.
- It refuses a library whose license fails the app's `licenses` policy, one that needs a newer Go, and moving NSGo off its releases.
- It writes nothing if interrupted.

### Custom registries

Name your team's libraries in `nsgo.yaml`:

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # resolve chart in @acme; bare names never check custom registries
nsgo add @acme/chart@v1.3.0          # pin a specific version
nsgo add -list                       # list NSGo's index and every configured registry's items (with their @prefix)
nsgo add -list @acme charts          # filter one registry by words across name, description and tags
```

A registry is a YAML file of `items`, each with a `name`, `module`, `description` and `license`. Remote ones are cached for offline use.

## Removing libraries

Once nothing imports a library, remove it:

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

It previews `go mod tidy` and refuses while a package still imports the library.

## Libraries from Go packages

Apps build without cgo. A library that needs a native library ships it prebuilt through `nsgo-natives.yaml`, and NSGo copies, signs and packages it with no step for the app author ([Native libraries](native-libraries.md)).
