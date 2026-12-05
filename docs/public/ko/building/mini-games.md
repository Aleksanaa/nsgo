---
title: 미니 게임
description: Go 게임을 WeChat과 Douyin 미니 게임으로 실행합니다.
group: 빌드와 배포
order: 90
---

실험적입니다. 미니 게임에는 페이지가 없고 Go가 앱 전체를 캔버스 하나에 그리므로 실시간 게임에 맞습니다. 두 플랫폼의 도구 모두에서 아직 실행해 보지 않았습니다.

## 실행

```sh
nsgo dev -target minigame_wechat
```

Douyin은 `minigame_douyin`, 둘 다는 `minigame`을 씁니다. 플랫폼의 개발자 도구에서 게임을 엽니다. 업로드는 [미니 프로그램](mini-programs.md#미리보기와-업로드)과 같습니다.

## 설정

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # 또는 portrait(기본)
  subpackages:                # 4 MB 메인 패키지에서 뺄 리소스
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

미니 게임은 미니 프로그램과 다른 자신의 AppID를 가집니다. WeChat의 도구는 AppID 없는 게임을 열지 않으니, 그 전에는 [샌드박스](https://developers.weixin.qq.com/sandbox)의 테스트 AppID를 쓸 수 있습니다.

## 되는 것

- 탭, 길게 누르기, 관성과 바운스가 있는 스크롤
- 캔버스, 이미지, 플랫폼 키보드를 쓰는 텍스트 필드, 소리, 글꼴, 햅틱, 클립보드, 링크
- `net/http`, `fetch`, `WebSocket`

아직 안 되는 것: 트랜지션(바로 바뀜), 마스크와 필터, 뒤로 버튼, 테마 변경, `core.Download`, Douyin의 `Scope.Secrets`.

## 캡슐 피하기

호스트의 메뉴와 닫기 버튼이 오른쪽 위 모서리를 덮고 그곳의 터치를 받습니다. 버튼은 그 틀인 `miniprogram.MenuButton(cx)` 밖에 두세요.

## 크기

메인 패키지는 최대 4 MB, 게임 전체는 WeChat에서 30 MB, Douyin에서 20 MB까지입니다. 넘으면 `build`가 무엇이 큰지 알려 줍니다.

큰 리소스는 `subpackages`로 `resources/` 아래의 파일, 폴더, 패턴을 지정해 메인 패키지에서 뺍니다. 서브 패키지는 게임이 그 파일을 처음 읽을 때, `preload: true`면 게임 시작 전에 불러옵니다.

## 셰이더

셰이더를 컴파일하거나 `gpu`를 쓰는 게임은 WebGL 2로 그립니다. 다른 게임은 2D로 그리며 약 0.5 MB 작습니다. `webgl: false`나 `true`로 직접 고릅니다.

- iOS의 WeChat은 고성능 모드에서만 WebGL 2가 됩니다. MP 콘솔에서 게임에 켜고, `ios_high_performance: true`를 설정하고, iPhone에서 시험하세요.
- WebGL 2를 쓸 수 없으면 셰이더는 아무것도 그리지 않고 `Env.SupportsGPU()`는 false입니다.

## 네트워킹

`net/http`, `fetch`, `WebSocket`은 그대로 동작합니다. MP 콘솔에서 게임의 허용 목록에 `https`와 `wss` 도메인을 넣으세요. WeChat은 `PATCH`를 보내지 않고, 소켓은 동시에 5개까지입니다.

## 친구 순위

`minigame.friend_ranking: true`를 설정합니다. `SetCloudStorage`로 각 플레이어의 점수를 저장하고, `ShowRanking`으로 친구 점수를 이미지에 그립니다.

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

게임이 자기 캔버스를 다시 읽을 수 없게 되므로 기본으로 꺼져 있습니다. Douyin은 `wxgame` 대신 `ttgame`을 씁니다. 광고나 결제 같은 다른 호스트 API는 [미니 프로그램](mini-programs.md#미니-프로그램과-미니-게임의-호스트-api)을 보세요.
