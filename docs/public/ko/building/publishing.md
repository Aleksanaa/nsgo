---
title: 게시와 업데이트
description: GitHub와 itch.io에 게시하고, 릴리스 채널과 단계적 출시로 앱이 스스로 업데이트하게 합니다.
group: 빌드와 배포
order: 36
---

## GitHub에 게시

빌드에 macOS, Windows 또는 Linux 타겟이 포함되어 있으면 `dist/releases`에는 `install.sh`와 `install.ps1`도 들어갑니다. 이 스크립트들은 `release.github`가 지정한 GitHub 저장소(없으면 앱의 Git 리모트 `origin` 저장소)의 릴리스에서 앱을 설치하며, 둘 다 없으면 `build`는 스크립트를 생성하지 않고 그 사실을 알립니다. `miniprogram/`을 제외한 최상위 파일들을 `v<version>` 태그의 릴리스에 업로드하세요(`release.tag_prefix`로 `v`를 바꿀 수 있으며 스크립트는 접두사의 URL 예약 문자를 인코딩합니다):

```sh
gh release create v1.2.0 dist/releases/*.*
```

그러면 사용자는 빌드가 출력해 주는 한 줄 명령으로 앱을 설치하거나 업데이트할 수 있습니다:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

macOS에서는 스크립트가 디스크 이미지에서 `/Applications`(쓰기 권한이 없으면 `~/Applications`)로 앱을 복사합니다. Linux에서는 `sudo`를 통해 `pacman`으로 Arch 패키지를, 없으면 `apt-get`이나 `dpkg`로 Debian 패키지를 설치합니다. Windows에서는 인스톨러를 무인(silent)으로 실행해 이미 앱이 설치된 위치에 설치합니다. 각 스크립트는 먼저 체크섬과 대조해 파일을 검증합니다. 앱 이름을 대문자로 바꾼 `<NAME>_VERSION`(예: `HELLO_VERSION=1.1.0`)으로 다른 버전을 설치할 수 있으며, `<NAME>_DOWNLOAD_URL`로 미러에서 다운로드할 수 있습니다.

## itch.io에 게시

`nsgo.yaml`의 `itch.project`에 itch.io 게임의 `owner/game` 슬러그를 설정하세요. 채널 이름을 재정의하려면 빌드 타겟별로 `itch.channels`를 설정합니다. 기본값은 웹 `html5`, macOS `osx-<arch>`, Windows `windows-<arch>`, Linux `linux-<arch>`입니다.

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

CI 시크릿에 `BUTLER_API_KEY`를 설정한 뒤 타겟을 빌드하고 업로드하세요.

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

`-output`이나 `-version`을 재정의할 때는 두 명령에 같은 값을 전달하세요. 업로드는 각 타겟의 패키지 디렉터리를 가져가 itch.io 버전을 빌드 버전으로 설정합니다. NSGo는 `PATH`에 있는 `butler`를 사용하거나 itch.io에서 고정된 버전을 다운로드합니다. 첫 번째 웹 업로드 후에는 itch.io 게임 타입을 HTML로 설정하고 브라우저에서 플레이 가능하도록 표시하세요. [Butler 문서](https://itch.io/docs/butler/pushing.html)

## 업데이트

`updates`는 플랫폼과 사용자가 앱을 받은 채널의 방식에 따라 앱이 스스로 최신 상태를 유지하도록 합니다:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen`은 파일을 쓰지 않고 키 쌍을 출력합니다. 공개 키는 `updates.key`에 넣어 커밋하고, 비밀 키는 저장소 밖에 두고 비밀번호 관리자 및 릴리스를 빌드하는 환경(예: GitHub Actions 시크릿)의 `NSGO_UPDATES_KEY`에 보관하세요. 각 direct 빌드는 비밀 키로 인스톨러에 서명하고 옆에 [Sparkle](https://sparkle-project.org) 포맷의 피드인 `appcast-<target>.xml`을 생성합니다. 앱은 이를 `feed` 아래에서 읽으므로 인스톨러와 함께 앱캐스트를 업로드하세요. 비밀 키가 없으면 macOS와 Windows는 서명된 인스톨러만 설치하므로 해당 앱캐스트를 작성하지 않으며, Linux와 Android 앱은 서명되지 않은 앱캐스트를 읽으면 패키지를 설치하는 대신 릴리스 페이지를 엽니다.

`-release-notes notes.md`를 지정하면 체인지로그의 한 섹션 같은 Markdown 릴리스 노트 파일을 각 앱캐스트에 넣으며, 파일 자체의 raw HTML은 제외한 채 HTML로 렌더링합니다. Sparkle과 WinSparkle은 업데이트 대화상자에 이를 표시하고, Linux와 Android의 프롬프트는 버전 아래에 최대 1,500자의 텍스트로 표시합니다. 앱에서는 `core.UpdateCheck.Notes`로 읽을 수 있습니다.

| 타겟 | direct 빌드의 업데이트 방식 |
| --- | --- |
| macOS | `build`가 앱에 포함하는 Sparkle이 매일 확인하고 새 버전을 안내하며 디스크 이미지를 다운로드해 서명을 검증한 뒤 설치하고 앱을 재시작합니다. 기본 앱 메뉴에는 Check for Updates…가 있으며 메뉴를 직접 구성하는 앱은 `updater.Check`로 추가합니다 |
| Windows | 실행 파일 옆의 WinSparkle이 동일한 작업을 수행하며, WinSparkle이 지원하는 언어일 경우 앱이 시작될 때 표시하는 언어를 사용하고, 인스톨러를 무인 실행해 새 버전을 시작합니다 |
| Linux, Android | 앱이 앱캐스트를 읽고 사용자가 업데이트를 선택하면 서명된 패키지를 디스크로 직접 스트리밍하며 검증하고 진행률을 보고한 뒤(`updater.Status` 및 플랫폼 작업 진행률 표시기), `pkexec dpkg`, `pkexec pacman`(`.pkg.tar.gz`/`.pkg.tar.zst`), 원자적 AppImage 교체(Linux에서는 재시작) 또는 Android 패키지 설치 프로그램으로 설치합니다. 이 외의 포맷이나 서명되지 않은 앱캐스트는 대신 릴리스 페이지를 엽니다 |
| iOS | 앱이 App Store에 업데이트를 확인하고 스토어의 앱 페이지를 엽니다 |

게시된 독립 실행형 웹 앱에서는 `updater.Check(cx)`가 실행 중인 릴리스를 새 `nsgo.json`과 비교해 확인 후 새로 고침을 제안하며, 같은 버전 레이블 아래에서 빌드 파일이 바뀐 것도 감지합니다. 앱캐스트 키는 필요하지 않으며 명시적 `none`/`steam` 채널은 여전히 확인을 비활성화하고, 임베드된 호스트는 자체적으로 리로드를 관리합니다. 미니 프로그램은 플랫폼의 업데이트 관리자를 사용하며 다운로드된 업데이트가 준비되었을 때만 재시작합니다. 이 타겟들은 앱이 업데이터를 호출할 때 확인하며, 미니 프로그램의 다운로드/확인 시점은 호스트에 속하고 자동 확인 설정 세터도 제공하지 않습니다. 커스텀 `cx.CheckForUpdates` 핸들러는 버전 레이블이 없을 수도 있는 준비된 업데이트에 대해 `UpdateCheck.Restart`를 사용합니다.

### 채널

채널은 누가 앱을 업데이트할지 결정합니다. `-channel`은 한 번의 빌드에 대해 `updates.channel`을 대체하므로 하나의 프로젝트로 채널마다 빌드할 수 있습니다:

| 채널 | 대상 | 패키지 |
| --- | --- | --- |
| `direct` | GitHub, 웹 사이트, Homebrew cask, winget(릴리스의 자체 파일을 설치함) | 위 표의 방식대로 자체 업데이트합니다 |
| `store` | App Store, Mac App Store, Microsoft Store, Google Play, Flathub 및 기타 스토어 | [스토어 패키지](stores.md)이며 자체 업데이터가 없습니다. iOS와 macOS는 키 없이 각 App Store에 문의하고, Google Play 설치본은 Play의 네이티브 업데이트 흐름을 사용할 수 있습니다 |
| `steam` | Steam | Steam이 업데이트하는 [디포 디렉터리](stores.md#steam-디포)를 생성합니다 |
| `none` | Linux 배포판 및 앱을 재패키징하는 모든 경우 | 아무것도 확인하지 않습니다 |

스토어는 자체 업데이트하는 앱을 거부하므로 반드시 direct가 아닌 `store` 빌드를 업로드하세요. macOS 또는 Windows 인스톨러가 포함된 각 direct 릴리스는 Homebrew cask(`dist/releases/homebrew/<name>.rb` — `auto_updates true`, 빌드된 디스크 이미지의 체크섬과 다운로드 URL, 각 앱 [커맨드](installers.md#커맨드)에 대한 `binary` 링크 선언)와 winget 다중 파일 매니페스트(`dist/releases/winget/<id>.yaml`, `<id>.installer.yaml`, 빌드된 NSIS 인스톨러용 `<id>.locale.en-US.yaml`)도 함께 작성합니다. 시스템이 앱을 누가 설치했는지 알려주는 곳에서는 앱도 이를 확인합니다. 다른 스토어에서 설치된 Android 앱, Flatpak이나 Snap, TestFlight 빌드는 업데이트를 해당 스토어에 맡깁니다. Google Play 설치본에서 수동으로 `updater.Check`를 호출하면 허용될 때 Play In-App Updates에 즉시 업데이트 흐름을 요청하며, Play가 동의, 다운로드, 설치, 재시작을 처리합니다. 개발 빌드는 이 흐름에 들어가지 않습니다. 독립 실행형 Android 패키지는 SDK를 번들하며, [임베딩 호스트](../embedding.md#android)는 Gradle을 통해 제공합니다.

### 앱에서 확인하기

`updater.Check(cx)`는 *업데이트 확인…* 메뉴 항목처럼 확인하고 결과를 표시하며, `updater.CheckInBackground(cx)`는 새 버전이 있을 때만 표시하고, `updater.CheckDaily(cx)`는 하루에 최대 한 번만 그 작업을 수행합니다. `updater.Status(cx)`는 Linux와 Android에서 실시간 다운로드 및 설치 진행률을 읽습니다. `automatic`이 켜져 있으면 앱은 Linux, direct Android 빌드, Apple App Store 빌드에서 시작할 때와 사용자가 앱으로 돌아올 때마다 이 방식으로 확인하며, 오프라인 등으로 확인이 실패하면 한 시간 뒤에 다시 시도합니다. 개발 빌드는 절대 업데이트하지 않습니다. Steam 빌드에서는 이 세 함수가 아무것도 하지 않습니다.

`updater.CapabilityOf(cx)`는 네트워크 요청 없이 이 사본이 어떻게 업데이트되는지 보고합니다(`ManagedSelf`, `ManagedPage`, `ManagedDevelopment`, `ManagedChannel`, `Store` 이름을 포함한 `ManagedStore`, 또는 `ManagedUnavailable`). 개발 빌드, 비활성화된 채널, 스토어 설치는 확인 시 이유별 설명을 내놓으며, `core.UpdateCheck.Err`는 잘못된 피드나 로드할 수 없는 번들 업데이터 같은 실패에만 사용됩니다.

바인딩 안에서 `updater.Status(cx)`를 읽으면 `Capability`, `AutomaticChecks`, `AutomaticDownloads`, `Available`, `Notes`, `LastCheck`를, 그리고 Linux와 Android에서는 업데이트의 `Phase`, `Loaded`, `Total`(프로그레스 바용 `Fraction()`)을 추적할 수 있습니다. `updater.SetAutomaticChecks(cx, on)`은 사용자의 선택을 저장하고 런타임에 일일 스케줄러를 변경합니다. Sparkle과 WinSparkle은 자체 환경설정을 관리하며, Linux, Android, iOS는 비공개 스토리지 파티션에 선택을 저장합니다. `updater.SetAutomaticDownloads(cx, on)`은 macOS에서만 지원되며 기본값은 `updates.automatic_downloads`이고, 다른 플랫폼은 false를 반환하고 세터를 무시합니다. 지원되지 않거나 외부에서 관리되는 빌드는 두 설정 모두 false를 보고합니다. WinSparkle은 발견 콜백 이후에 앱캐스트를 읽어 발견된 업데이트 메타데이터를 보고하며, 설치는 여전히 WinSparkle이 제어합니다. Linux는 시작 시 Debian 또는 Arch 패키지 소유권과 AppImage 여부를 확인하며, 해당 사본들은 `ManagedSelf`를 보고하고 패키징되지 않은 기타 사본은 확인 전에 `ManagedPage`를 보고합니다.
