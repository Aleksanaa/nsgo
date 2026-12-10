---
title: Docs and the website
description: Write a page of these docs, translate it, run the website and keep the agents' skill current.
group: Contributing
order: 113
---

## A page

These docs are the Markdown in `docs/public/`, readable on GitHub as they are. Each language's folder mirrors `en/` path for path; a page missing in a language shows the English one with a notice. Each page starts with front matter:

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group` is the page's group in the sidebar, in the page's language, and `order` places it. The groups follow a reader's way in: tutorials, core concepts, components, the toolchain, platform features, building and releasing, then writing components and contributing. A page without a group, such as the introduction, comes before them.
- The layout shows the title and the description, so the body starts at `##`.

Link between pages with relative `.md` links (`[Testing](testing.md#run-on-a-platform)`); the site turns them into its URLs. Each page answers one question; how NSGo works inside stays in `docs/architecture/`.

## Writing a page

Readers skim for the task in front of them, so a page leads with what most of them need and leaves the rest for later:

1. **The common case first.** Open with the shortest command or code that works, in a sentence or two of context; what is experimental or required says so here.
2. **One task to a section.** Name each `##` after what the reader wants to do ("Preview and upload"), with a sentence on what it does, its code, then short bullets.
3. **Tables and lists over prose** for options, platforms, limits and what works where. A paragraph holds one idea, in a few sentences.
4. **Short and plain.** Short sentences in everyday words; cut what the reader would not miss. How the tool decides, time limits and rare edge cases stay in `docs/architecture/`, code comments and the skill.

Split a page that covers two things a reader looks for separately, as mini programs and mini games are. Keep the headings other pages, the skill or the READMEs link to.

## The website

The source of nsgo.dev is in [nsgo-website](https://github.com/nsgo-dev/nsgo-website), whose build reads `docs/public/`, `benchmark/results/`, `examples/gallery` and `examples/previews` from this repository. Merging a change here does not publish it: a maintainer runs the [Website workflow](https://github.com/nsgo-dev/nsgo-website/actions/workflows/website.yml) by hand. To run the site yourself, with [Bun](https://bun.com) 1.4 or later:

```sh
git clone https://github.com/nsgo-dev/nsgo-website
cd nsgo-website/source
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

Set `NSGO_WEBSITE_REPOS` to a folder that holds your checkout as `<folder>/nsgo-dev/nsgo` to see your own changes instead of `main`. The site's [README](https://github.com/nsgo-dev/nsgo-website#readme) says how it is built and published.

## For agents

The website also publishes the English pages for language models: `/llms.txt` lists them, `/llms-full.txt` holds them all and `/docs/<page>.md` holds one, with absolute links and without the code blocks' marks ([`llms.ts`](https://github.com/nsgo-dev/nsgo-website/blob/main/source/src/lib/llms.ts)). They follow the pages with no step of their own.

`skills/nsgo/` is the skill agents install with `bunx skills add nsgo-dev/nsgo`: `SKILL.md` with the rules an app follows, and `references/` read when a task needs them. Change it in the same change as the docs when what an app writes, the tool's commands, testing or packaging change; keep it to what an agent must follow and link the docs for the rest. `go tool nsgo test -run TestSkills .` checks its front matter, its links and every name of NSGo's it mentions.
