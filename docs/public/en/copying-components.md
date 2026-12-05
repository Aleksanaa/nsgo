---
title: Copying components
description: Copy components such as chat and file-picker into your app with nsgo add, and keep them up to date.
group: Components
order: 53
---

When you need to change a component rather than configure it, copy it into your app. The copy is then your own Go code.

## Copy one

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

NSGo's copyable components are `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor` and `terminal`. Any module can declare its own in `nsgo-module.yaml`; copy them with `nsgo add <module>#<component>`.

Copies go in `components/<package>` beside `nsgo.yaml`. Change the folder in `nsgo.yaml`:

```yaml
components:
  dir: ui/components
```

`nsgo add` shows its plan before writing. It verifies the download, refuses risky code, rewrites imports to the copy's path, generates its translations and adds what it needs to `go.mod`.

## See what you changed

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

Each copy holds an `nsgo-copy.yaml` recording where it came from, which `nsgo diff` compares against.

## Update a copy

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` keeps your edits: files only the author changed are updated, files only you changed stay. When both of you changed a file, it stops without writing; carry your edits over by hand:

1. `nsgo diff chat > chat.patch` saves your edits.
2. Undo your edits to the conflicting file.
3. `nsgo add chat@v0.5.0` takes the new version.
4. Apply `chat.patch` again, then run `nsgo diff chat` and `nsgo check`.

## When NSGo upgrades

A copy may stop compiling after NSGo changes its API. `nsgo add` warns before an upgrade that would break a copy. `nsgo check` warns when a copy's version differs from the one `go.mod` requires, and names the copy when it fails to build, with the commands to update it.

## Licenses

License files travel with the copy, and `nsgo build` lists the copy in `THIRD_PARTY_NOTICES.txt`. For Apache-2.0 components such as `chat`, mark the files you change; `nsgo diff -stat` lists them.
