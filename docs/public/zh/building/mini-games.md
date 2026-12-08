---
title: 小游戏
description: 把 Go 游戏作为微信和抖音小游戏运行。
group: 构建与发布
order: 90
---

试验性支持。小游戏没有页面：Go 把整个应用画在一块画布上，适合实时游戏。两个平台的开发者工具都还没有实际运行过。

## 运行

```sh
nsgo dev -target minigame_wechat
```

抖音用 `minigame_douyin`，`minigame` 同时构建两者。它会在平台的开发者工具中打开游戏。上传方式与[小程序](mini-programs.md#预览与上传)相同。

## 配置

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # 或 portrait（默认）
  subpackages:                # 放到 4 MB 主包之外的资源
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

小游戏有自己的 AppID，不是小程序的。微信开发者工具没有 AppID 时打不开小游戏，可以先用[测试号](https://developers.weixin.qq.com/sandbox)的 AppID。

## 支持什么

- 点按、长按，以及带惯性和回弹的滚动
- 桌面端微信和微信开发者工具模拟器上的物理键盘输入（当宿主提供 `onKeyDown` / `onKeyUp` 时）
- 画布、图片、使用平台键盘的文本框、声音、字体、振动反馈、剪贴板和链接
- `net/http`、`fetch` 和 `WebSocket`

暂不支持：过渡动画（变化会立即呈现）、遮罩和滤镜、返回键、主题切换、`core.Download`，以及抖音上的 `Scope.Secrets`。

## 避开胶囊按钮

宿主的菜单和关闭按钮盖在屏幕右上角，并接收那里的触摸。把你的按钮放在 `miniprogram.MenuButton(cx)` 给出的范围之外。

## 大小

主包最多 4 MB，整个游戏在微信上最多 30 MB、在抖音上最多 20 MB。超出时 `build` 会指出是什么太大。

用 `subpackages` 把大资源移出主包，可以按 `resources/` 下的文件、目录或模式指定。分包在游戏第一次读取其中文件时加载；设置 `preload: true` 则在游戏启动前加载。

## 着色器

编译着色器或使用 `gpu` 的游戏通过 WebGL 2 绘制，其他游戏以 2D 绘制，体积小约 0.5 MB。也可以用 `webgl: false` 或 `true` 自己指定。

- 微信在 iOS 上只有高性能模式才有 WebGL 2：先在公众平台为游戏开通，再设置 `ios_high_performance: true`，并在 iPhone 上测试。
- WebGL 2 不可用时，着色器什么都不画，`Env.SupportsGPU()` 为 false。

## 网络

`net/http`、`fetch` 和 `WebSocket` 无需改动即可使用。在公众平台把你的 `https` 和 `wss` 域名加入合法域名。微信不支持 `PATCH`，最多同时打开 5 个 socket。

## 好友排行

设置 `minigame.friend_ranking: true`。用 `SetCloudStorage` 保存玩家的分数，再用 `ShowRanking` 把好友的分数画进一张图片：

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

它默认关闭，因为开启后游戏无法读回自己画布的内容。抖音用 `ttgame` 代替 `wxgame`。广告、支付等其他宿主接口见[小程序](mini-programs.md#小程序与小游戏的宿主接口)。
