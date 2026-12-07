# Community posts

Articles, project updates and release notes published on <https://nsgo.dev/community/>.

## Directory layout

Place Markdown files under a language folder matching a supported website language (`en/`, `zh/`, `ja/`, ...), using the same filename (slug) across translations:

```text
docs/community/
  en/
    nsgo-0-5-0.md
    introducing-nsgo-community.md
  zh/
    nsgo-0-5-0.md
    introducing-nsgo-community.md
```

A language without a translation automatically displays the English copy with a notice. If a post only exists in a non-English language, other language routes fall back to that copy.

## Front matter

```yaml
---
title: NSGo 0.5.0
description: Mini games for WeChat and Douyin, moejs TSX runtime, MCP test recording and desktop drag-out.
date: 2026-12-04
category: release # article | update | release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.5.0 # optional, typically for releases
tags: [release, mini-games, tsx, mcp] # optional
draft: false # optional, set true to exclude from listings and RSS
---
```

- Start the body at `##` — the page layout renders `title` and `description` as the header.
- Relative `.md` links between community posts (e.g. `[NSGo 0.5.0](nsgo-0-5-0.md)`) and to public docs (e.g. `[Getting started](../../public/en/getting-started.md)`) work on GitHub and are rewritten to site URLs at build time.
- Every language automatically gets an RSS 2.0 feed at `/community/rss.xml` (and `/<lang>/community/rss.xml`).
