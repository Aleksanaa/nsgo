---
title: 웹 뷰, 비디오, 카메라
description: 앱 안에서 웹 페이지를 보여 주고, 비디오를 재생하고, 카메라를 미리 봅니다.
group: 핵심 개념
order: 25
---

## 웹 뷰

`core.WebView`는 웹 페이지나 HTML을 보여 줍니다.

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- `core.Ref`를 붙이면 `Load`, `Reload`, `GoBack`, `GoForward`, `Evaluate`를 호출할 수 있습니다.
- `OnNavigationStateChange`는 URL, 제목, 기록을 보고합니다.
- `UserAgent`는 사용자 에이전트를 바꾸고, `UserAgentSuffix`는 뒤에 덧붙입니다.
- `InjectedJavaScriptBeforeContent`는 페이지 자체 스크립트보다 먼저 스크립트를 실행합니다.

tvOS와 미니 프로그램에는 웹 뷰가 없습니다. 거기서는 `cx.Env().HasWebView()`가 false이고 뷰는 `OnError`로 오류를 보고하므로, 다른 것을 보여 주세요.

### 권한과 제한

- **카메라와 마이크**: `Media`를 `core.WebCamera`, `core.WebMicrophone` 또는 둘 다로 하고 `nsgo.yaml`에 권한을 선언합니다([권한](permissions.md)).
- **페이지가 불러올 수 있는 것**: `Subresources`는 스크립트, 이미지, 요청을 제한합니다. 직접 쓰지 않은 HTML에는 `&core.WebSubresources{Schemes: []string{"data"}}` 등.
- **팝업**: `OnOpenWindow`가 새 창 요청을 받습니다. URL을 직접 열거나 무시합니다.
- **다운로드**: `OnDownload`는 앱 데이터 폴더에 파일을 저장하며, 없으면 다운로드가 취소됩니다.
- **소리**: `Muted`는 페이지를 음소거합니다.
- **휴대폰 레이아웃**: `Mobile`은 데스크톱에서 페이지를 휴대폰처럼 보여 줍니다.

## 비디오

`core.Video`는 플랫폼의 플레이어로 파일이나 URL을 재생합니다.

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`, `Rate`, `Muted`로 재생을 제어하고, `Func` 형태는 시그널을 따릅니다. `OnPlay`와 `OnPause`는 기본 컨트롤 조작을 보고하므로 상태를 맞춰 주세요.
- `OnLoad`는 재생 속도를 바꿀 수 있는지 등의 `VideoInfo`를 줍니다.
- `Headers`는 Android, Apple 플랫폼, Linux에서 `Referer` 같은 HTTP 헤더를 보냅니다.
- `AudioSource`는 Apple 플랫폼에서 별도 파일의 소리를 재생합니다.
- 투명 비디오: Apple 플랫폼은 알파가 있는 HEVC, Linux와 지원 브라우저는 알파가 있는 VP9 WebM. 알파를 유지할 수 없으면 `OnError`에 `core.MediaErrorAlphaUnsupported`인 `*core.MediaError`가 옵니다.

Linux에서 비디오에는 GStreamer 플러그인이 필요하며, 속도 변경에 `scaletempo`, HTTP에 `souphttpsrc`가 필요합니다.

## 카메라 미리보기

`core.CameraPreview`는 macOS에서 실시간 카메라 화면을 레이아웃 안에 보여 줍니다.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device`는 `cx.Env().Cameras()`에서 하나를 고르며, 비우면 기본 카메라입니다.
- 처음 보일 때 카메라 권한을 요청하므로 `apple.info`에 `NSCameraUsageDescription`이 필요합니다. 거부되면 `OnError`에 `core.CodeDenied`가 옵니다.
- `cx.Env().CanPreviewCamera()`로 플랫폼 지원 여부를 압니다.
