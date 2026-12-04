# Catch the Star

The smallest mini game worth trying on a phone: a star jumps around the screen, every tap on it scores, a round lasts 20 seconds, and the best score is kept in storage.

![A round of Catch the Star: the start panel, 39 taps on the star, and the result](https://files.sugi.moe/0oeqadum.gif)

It makes no network request, so it runs on a device before the MP console lists any server domain. The score bar sits at the bottom, inside the safe area, because WeChat keeps its capsule button over the top right corner ([#3116](https://github.com/nsgo-dev/nsgo/issues/3116)).

## Run it

1. Give it the game's AppID from the MP console in `nsgo.yaml`. WeChat's developer tool opens no mini game without one, and a test account's AppID works too:

   ```yaml
   minigame:
     appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
   ```

2. Build it and open it in WeChat's developer tool, with its service port on (Settings, Security):

   ```sh
   go tool nsgo build -target minigame_wechat -run examples/minigame
   ```

   `minigame_douyin` builds Douyin's, and `-target minigame` builds both.

3. Try it on a phone: preview it and scan the QR code with WeChat.

   ```sh
   go tool nsgo publish miniprogram -target minigame_wechat -preview qr.png examples/minigame
   ```

## Test it

```sh
go tool nsgo test ./examples/minigame
```

`app_test.go` plays a round on a manual clock: three taps score 3, the round ends after 20 seconds, and the best score is shown and stored.

[Mini games](../../docs/public/en/building/mini-programs.md#mini-games) in the building guide cover the rest: subpackages, audio, networking and what is not drawn yet.
