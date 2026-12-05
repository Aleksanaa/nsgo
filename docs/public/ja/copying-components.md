---
title: コンポーネントのコピー
description: nsgo add で chat や file-picker などのコンポーネントをアプリにコピーし、最新に保つ。
group: コンポーネント
order: 53
---

コンポーネントを設定するだけでなく変更したいときは、アプリにコピーします。コピーしたものは自分の Go コードになります。

## コピーする

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

NSGo のコピー可能なコンポーネントは `chat`、`code-editor`、`commit-graph`、`diff-view`、`file-picker`、`flow-diagram`、`rich-editor`、`terminal` です。どのモジュールも `nsgo-module.yaml` で自分のコンポーネントを宣言でき、`nsgo add <module>#<component>` でコピーできます。

コピーは `nsgo.yaml` の隣の `components/<package>` に置かれます。`nsgo.yaml` でフォルダを変えられます。

```yaml
components:
  dir: ui/components
```

`nsgo add` は書き込む前に計画を表示します。ダウンロードを検証し、危険なコードを拒否し、インポートをコピーのパスに書き換え、翻訳を生成し、必要なものを `go.mod` に加えます。

## 変更点を見る

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

各コピーには出所を記録した `nsgo-copy.yaml` があり、`nsgo diff` はそれと比較します。

## コピーを更新する

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` はあなたの編集を残します。作者だけが変えたファイルは更新され、あなただけが変えたファイルはそのままです。両方が同じファイルを変えた場合は何も書かずに止まるので、編集を手で移します。

1. `nsgo diff chat > chat.patch` で編集を保存します。
2. 衝突したファイルの編集を元に戻します。
3. `nsgo add chat@v0.5.0` で新しいバージョンを取り込みます。
4. `chat.patch` を当て直し、`nsgo diff chat` と `nsgo check` を実行します。

## NSGo のアップグレード時

NSGo が API を変えると、コピーがコンパイルできなくなることがあります。アップグレードでコピーが壊れるなら `nsgo add` が事前に警告します。コピーのバージョンが `go.mod` の要求と違うと `nsgo check` が警告し、ビルドに失敗したときはどのコピーかと更新のコマンドを示します。

## ライセンス

ライセンスファイルはコピーと一緒に移り、`nsgo build` は `THIRD_PARTY_NOTICES.txt` にコピーを載せます。`chat` などの Apache-2.0 のコンポーネントでは、変更したファイルに印を付けてください。`nsgo diff -stat` が一覧にします。
