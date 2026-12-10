---
title: ドキュメントとサイト
description: ドキュメントのページを書いて翻訳し、サイトを動かし、エージェント用のスキルを最新に保つ。
group: コントリビュート
order: 113
---

## ページ

このドキュメントは `docs/public/` の Markdown で、GitHub でもそのまま読めます。各言語のフォルダは `en/` とパスを揃え、翻訳がないページは英語版を案内付きで表示します。各ページはフロントマターで始まります。

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group` はページの言語で書くサイドバーのグループで、`order` で位置を決めます。グループは読者の道筋に沿います。チュートリアル、コアコンセプト、コンポーネント、ツールチェーン、プラットフォーム機能、ビルドとリリース、そしてコンポーネントを書く、コントリビュートです。グループのないページ（イントロダクションなど）はその前に来ます。
- レイアウトがタイトルと説明を表示するので、本文は `##` から始めます。

ページ間は相対の `.md` リンクでつなぎ（`[Testing](testing.md#run-on-a-platform)`）、サイトがその URL に変えます。各ページは 1 つの問いに答え、NSGo の内部のしくみは `docs/architecture/` に置きます。

## ページの書き方

読者は目の前の作業のために拾い読みするので、ページは多くの人に必要なものから始め、残りはあとに回します。

1. **よくある場合を先に**。1〜2 文の前置きのあとに、動く最短のコマンドかコードを置きます。実験的なものや必要な前提はここで述べます。
2. **1 つの節に 1 つの作業**。各 `##` には読者がしたいこと（「プレビューとアップロード」）の名前を付け、何をするかを 1 文、コード、短い箇条書きの順にします。
3. **散文より表とリスト**。オプション、プラットフォーム、制限、どこで何が動くかに使います。1 段落に 1 つの考えを、数文で。
4. **短く平易に**。短い文と普段の言葉で書き、読者が困らないものは削ります。ツールの判断の仕方、時間の上限、まれなケースは `docs/architecture/`、コードのコメント、スキルに置きます。

読者が別々に探す 2 つのことを扱うページは、ミニプログラムとミニゲームのように分けます。ほかのページ、スキル、README がリンクする見出しは残してください。

## サイト

nsgo.dev のソースは [nsgo-website](https://github.com/nsgo-dev/nsgo-website) にあり、ビルド時にこのリポジトリの `docs/public/`、`benchmark/results/`、`examples/gallery`、`examples/previews` を読み込みます。ここで変更をマージしても公開はされず、メンテナーが [Website workflow](https://github.com/nsgo-dev/nsgo-website/actions/workflows/website.yml) を手動で実行します。自分でサイトを動かすには、[Bun](https://bun.com) 1.4 以降を用意して実行します。

```sh
git clone https://github.com/nsgo-dev/nsgo-website
cd nsgo-website/source
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

`NSGO_WEBSITE_REPOS` に、チェックアウトを `<folder>/nsgo-dev/nsgo` として置いたフォルダーを指定すると、`main` の代わりに自分の変更を表示できます。サイトのビルドと公開の方法は、サイトの [README](https://github.com/nsgo-dev/nsgo-website#readme) にあります。

## エージェント向け

サイトは英語のページを言語モデル向けにも公開します。`/llms.txt` が一覧し、`/llms-full.txt` がすべてを、`/docs/<page>.md` が 1 ページを、絶対リンクとコードブロックの印なしで持ちます（[`llms.ts`](https://github.com/nsgo-dev/nsgo-website/blob/main/source/src/lib/llms.ts)）。ページに追従するので、別の手順はありません。

`skills/nsgo/` はエージェントが `bunx skills add nsgo-dev/nsgo` でインストールするスキルです。アプリが従う規則の `SKILL.md` と、必要なときに読む `references/` があります。アプリの書き方、ツールのコマンド、テスト、パッケージ化が変わったら、ドキュメントと同じ変更でスキルも変えてください。エージェントが従うべきことだけに絞り、残りはドキュメントにリンクします。`go tool nsgo test -run TestSkills .` がフロントマター、リンク、言及した NSGo の名前を確かめます。
