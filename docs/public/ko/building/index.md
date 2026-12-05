---
title: 빌드
description: 모든 타깃용 릴리스 패키지를 빌드하고 배포할 파일을 찾습니다.
group: 빌드와 배포
order: 80
---

## 빌드

```sh
nsgo build
```

`build`는 `nsgo.yaml`의 `build.targets`에 있는 각 타깃용 릴리스 패키지를 만듭니다.

- `-target`으로 다른 것을 고르며, `all`은 Go와 Xcode만 필요한 모든 타깃입니다.
- 실험적 타깃: `miniprogram`과 [미니 프로그램](mini-programs.md), `minigame`과 [미니 게임](mini-games.md), [HarmonyOS](harmonyos.md)용 `harmonyos`. `android_x64`에는 Android NDK가 필요합니다.
- `-run`은 이 기기에서 빌드 결과를 실행하거나, `-device`로 고른 기기에 설치합니다.

## 배포할 것

모두 `dist/releases`에 들어갑니다.

| `dist/releases` 내부 | 내용 |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | macOS, Windows, Linux용 [인스톨러](installers.md) |
| `*.AppImage.zsync` | AppImageUpdate 및 호환 런처용 델타 업데이트 제어 파일 |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | 스토어 또는 기기 배포용 iOS, tvOS, Android 패키지 |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` 및 `flatpak/` | `store` 빌드의 [스토어 패키지](stores.md) |
| `install.sh`, `install.ps1` | [GitHub 릴리스](publishing.md#github에-게시)에서 앱을 설치하는 스크립트 |
| `appcast-<target>.xml` | 앱이 [업데이트](publishing.md#업데이트)를 확인하는 피드 |
| `homebrew/<name>.rb`, `winget/` | 직접 배포(direct)용 [Homebrew cask 및 winget 매니페스트](publishing.md#채널) |
| `*-web.zip` | 압축 해제 후 그대로 서빙할 수 있는 웹 사이트 |
| `miniprogram/<platform>/` | 각 플랫폼 개발자 도구에서 업로드할 미니 프로그램 프로젝트 |

파일 이름은 `hello-1.2.0-windows-x64-setup.exe`처럼 `<name>-<version>-<system>-<arch>`이며, 각각 옆에 `.sha256`이 있습니다. 다른 버전을 빌드하면 먼저 폴더를 비웁니다.

웹 빌드에는 미리 압축한 `.wasm.br`과 `.wasm.gz`가 들어 있습니다. 제공 방법은 [웹에 게시하기](../web.md)를 보세요.

## 고정된 패키징 다운로드

`nsgo fetch -target linux_x64,macos_arm64,windows_x64`는 `build`가 패키징을 위해 내려받는 파일을 URL과 체크섬과 함께 나열합니다. 오프라인 CI에서는 그 파일들을 폴더에 넣고 `NSGO_DOWNLOADS_DIR`로 가리킵니다. Go 모듈과 [라이브러리의 네이티브 파일](../libraries.md#go-패키지의-네이티브-코드)은 포함되지 않습니다.

## 터미널

`nsgo dev -target tui`는 터미널에서 앱을 실행하고, `nsgo build -target tui_macos_arm64`(또는 다른 `tui_` 타깃)는 콘솔 실행 파일을 만듭니다. 셀 하나는 8×16포인트입니다. 텍스트, 테두리, 스크롤, 포커스, 편집은 되지만 캔버스, 이미지, 미디어, 애니메이션은 아직입니다. `dev`가 터미널을 쓰는 동안 로그는 `.nsgo/tui.log`로 갑니다. `examples/tui`를 보세요.

## 라이선스 고지

`build`는 앱이 링크하는 모든 것의 라이선스가 담긴 `THIRD_PARTY_NOTICES.txt`를 패키지에 넣습니다. `core.ThirdPartyNotices()`가 그것을 반환하므로 크레딧 화면에 쓸 수 있습니다.

알 수 없는 라이선스는 빌드를 실패시키고, 카피레프트 라이선스는 경고합니다. 규칙을 바꾸거나 검토한 모듈을 허용할 수 있습니다.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## 다른 앱에 임베드

`-embed`는 앱을 직접 만든 iOS나 Android 앱용 XCFramework나 AAR로 패키징합니다. [임베딩](../embedding.md)을 보세요.
