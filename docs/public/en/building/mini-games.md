---
title: Mini games
description: Run Go games as WeChat and Douyin mini games.
group: Build and release
order: 90
---

Experimental. A mini game has no pages: Go paints the whole app onto one canvas, which suits real-time games. Neither platform's tool has run one yet.

## Run

```sh
nsgo dev -target minigame_wechat
```

Use `minigame_douyin` for Douyin, or `minigame` to build both. This opens the game in the platform's developer tool. Upload it as [a mini program](mini-programs.md#preview-and-upload).

## Configure

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # or portrait, the default
  subpackages:                # resources kept out of the 4 MB main package
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

A mini game has its own AppID, not its mini program's. WeChat's tool will not open a game without one; a test AppID from [the sandbox](https://developers.weixin.qq.com/sandbox) works meanwhile.

## What works

- Taps, long presses and scrolling with inertia and bounce
- Physical keyboard input on desktop WeChat and WeChat DevTools' simulator (when the host provides `onKeyDown` / `onKeyUp`)
- Canvases, images, text fields with the platform's keyboard, sound, fonts, haptics, the clipboard and links
- `net/http`, `fetch` and `WebSocket`

Not yet: transitions, which change at once; masks and filters; the back button; theme changes; `core.Download`; and `Scope.Secrets` on Douyin.

## Keep clear of the capsule

The host's menu and close buttons sit over the top-right corner and take its touches. Keep your buttons outside `miniprogram.MenuButton(cx)`, their frame.

## Size

The main package holds at most 4 MB, and the whole game 30 MB on WeChat or 20 MB on Douyin. `build` names what is too large.

Move big resources into `subpackages`, by file, folder or pattern under `resources/`. A subpackage loads the first time the game reads one of its files, or before the game starts with `preload: true`.

## Shaders

A game that compiles shaders or uses `gpu` draws through WebGL 2. Other games draw in 2D and are about 0.5 MB smaller. Set `webgl: false` or `true` to choose yourself.

- WeChat on iOS has WebGL 2 only in high-performance mode: enable it for the game in the MP console, set `ios_high_performance: true`, and test on an iPhone.
- Where WebGL 2 fails, shaders draw nothing and `Env.SupportsGPU()` is false.

## Networking

`net/http`, `fetch` and `WebSocket` work unchanged. Add your `https` and `wss` domains to the game's allowlist in the MP console. WeChat sends no `PATCH` and keeps at most 5 sockets open.

## Friend ranking

Set `minigame.friend_ranking: true`. Save each player's score with `SetCloudStorage`, then draw their friends' scores into an image with `ShowRanking`:

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

It stays off by default, as it stops the game reading back its own canvases. Douyin uses `ttgame` in place of `wxgame`. The other host APIs, such as ads and payments, are in [Mini programs](mini-programs.md#mini-program-and-mini-game-host-apis).
