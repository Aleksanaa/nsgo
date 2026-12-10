---
title: 미니 프로그램
description: Go 앱을 WeChat, QQ, Alipay, Douyin 미니 프로그램으로 실행하고 업로드합니다.
group: 빌드와 배포
order: 89
---

실험적입니다. 미니 프로그램으로 실행되는 것은 Go 앱이며 TSX 앱은 되지 않습니다. 실시간 게임은 [미니 게임](mini-games.md)으로 빌드하세요.

## 실행

```sh
nsgo dev -target miniprogram_wechat
```

플랫폼의 개발자 도구에서 앱을 열고, 저장하면 다시 빌드합니다.

| 타깃 | 개발자 도구 |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), 서비스 포트를 켬(설정 → 보안) |
| `miniprogram_qq` | [QQ 개발자 도구](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Douyin 개발자 도구](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

`nsgo.yaml`에 플랫폼별 AppID를 적습니다. 없으면 WeChat은 테스트용 AppID로 미리 봅니다.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # 2 MB 메인 패키지 밖으로 빼는 리소스
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## 제한

- **패키지당 2 MB**: 메인 패키지와 각 서브패키지는 각각 2 MB 안에 들어가야 합니다. 모듈이 압축 후 2 MB를 넘으면 `nsgo.yaml`에 `wasm.split: off`를 지정하지 않는 한 `nsgo build`가 링크 후 서브패키지(`nsgo-app`, `nsgo-app-1`, … 및 선택적 `nsgo-data-0` 블롭)로 자동 분할합니다. `wasm.mode`(기본값 `shared`, 호스트가 인스턴스 간 가변 WebAssembly 전역을 임포트할 수 없으면 `memregs`, 단일 `.wasm`을 유지하면서 데이터를 서브패키지로 외부화하려면 `data`)와 `core.Deferred` / `wasm.chunks`로 무거운 화면을 온디맨드 서브패키지로 지연할 수 있습니다(`subpackage:`로 `miniprogram.subpackages`와 함께 배치 가능). 큰 리소스는 `resources/` 아래 파일, 폴더 또는 `path.Match` 패턴으로 `miniprogram.subpackages`에 옮깁니다. 서브패키지는 앱이 그 안의 파일을 처음 읽을 때(`Scope.ReadAsset`, 이미지, 동영상 또는 번들 폰트) 로드되거나 `preload: true`로 앱 시작 전에 로드됩니다.
- **쓸 수 없는 것**: 웹 뷰, 직접 만든 네이티브 컴포넌트, 셰이더, `gpu`.
- **캔버스**: QQ, Alipay, Douyin에서는 바뀔 때마다 그림으로 보내므로 애니메이션이 끊깁니다. WeChat은 애니메이션 캔버스를 바로 그립니다.
- **WeChat에서만 시험했습니다**. Alipay에서는 뒤로 가기, 키프레임, 키보드 높이가 아직 안 됩니다.

## 알아둘 점

- 플랫폼의 내비게이션 바에 앱 제목이 보입니다. `miniprogram.custom_navigation: true`면 앱이 페이지 전체를 씁니다.
- Alipay와 오래된 Douyin에는 안전한 난수 원천이 없어 `Env.HasSecureRandom()`이 false입니다. 키와 토큰은 서버에서 만드세요.
- WeChat에서 `Speak`를 쓰려면 MP 콘솔에서 WechatSI 플러그인(`wx069ba97219f66d99`)을 켜고 `miniprogram.wechat_speech_plugin: "0.3.5"`를 설정합니다.

## 미리보기와 업로드

WeChat과 Douyin만 되며, 미니 프로그램과 [미니 게임](mini-games.md) 모두에 씁니다. 먼저 빌드합니다.

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

플랫폼의 도구를 설치하고 한 번 로그인합니다.

| 플랫폼 | 설치 | 로그인 |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | `NSGO_MINIPROGRAM_UPLOAD_KEY`를 코드 업로드 키로(MP 콘솔 → 개발 설정) |
| WeChat(키 없이) | — | WeChat DevTools에 로그인 |
| Douyin 미니 프로그램 | `npm i -g tt-ide-cli` | `tma login` |
| Douyin 미니 게임 | `npm i -g tt-minigame-ide-cli` | `tmg login` |

AppID는 `nsgo.yaml`에서 오며 `NSGO_MINIPROGRAM_APP_ID`로 덮어씁니다. WeChat이 이 기기의 IP를 거부하면 오류에 키 허용 목록에 넣을 주소가 나옵니다.

## 미니 프로그램과 미니 게임의 호스트 API

`miniprogram` 패키지는 WeChat과 Douyin의 공유, 광고, 결제, 구독 메시지, 친구 순위, 게임 클럽 버튼을 호출합니다. 다른 곳에서는 호출이 `miniprogram.ErrUnsupported`를 반환합니다.

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "Beat level " + level.Get(), Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| API | WeChat 미니 게임 | WeChat 미니 프로그램 | Douyin 미니 게임 | Douyin 미니 프로그램 |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **공유**: 공유 메뉴는 `OnShareRequest`가 반환하는 카드를 공유하며, 카드는 그 `Query`로 앱을 열고 `LaunchOptions`와 `OnShow`가 읽습니다.
- **결제**: `RequestPayment`의 필드는 앱 서버가 서명합니다. 제공하기 전에 서버에서 주문을 확인하세요.
- **친구 순위**: [미니 게임](mini-games.md#친구-순위)을 보세요.
- **플랫폼 판별**: `miniprogram.Current()`는 미니 프로그램인지 미니 게임인지, 어느 플랫폼인지 알려 줍니다. 앱 밖으로 가는 링크처럼 심사에서 거절되는 것을 숨기는 데 씁니다.
