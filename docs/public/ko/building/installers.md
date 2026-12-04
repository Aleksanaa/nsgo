---
title: 설치 프로그램
description: 데스크톱용 디스크 이미지, Windows 설치 프로그램, Linux 패키지와 앱과 함께 배포하는 명령줄 프로그램.
group: 빌드와 배포
order: 33
---

데스크톱 타겟에 대해 `build`는 사용자가 앱을 설치할 수 있는 파일을 `dist/releases`에 작성하며 각각 `.sha256` 체크섬을 함께 생성합니다:

| 타겟 | 인스톨러 |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`: 앱, 화살표, 드래그해 넣을 Applications 링크를 표시하는 디스크 이미지로, `sign.identity`로 서명하고 [공증](signing.md#공증)합니다 |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`: 사용자 단위로 설치하고, 재설치 시 사용자가 이전에 고른 폴더에 설치하며, 실행 중인 앱을 종료하고, 시작 메뉴 바로가기와 선택적 바탕화면 바로가기, 그리고 자신이 설치한 파일만 지우는 언인스톨러를 포함하는 네이티브 Windows 인스톨러입니다. 앱이 Windows 패키지에 서명할 때 [`sign.certificate`로 함께 서명](signing.md#windows-패키지-서명)합니다. `windows.command_line`은 `.com` 동반 파일도 설치하고 앱 폴더를 사용자의 `Path`에 추가하므로 설치 후 연 콘솔에서 앱 커맨드를 실행할 수 있고, Win+R 역시 동반 파일을 찾아 앱을 시작하고 열었던 콘솔을 닫습니다. 언인스톨러는 인스톨러가 추가했던 경우에만 `Path`에서 폴더를 빼며 기존 항목은 건드리지 않습니다 |
| Linux | Debian/Ubuntu용 `<name>-<version>-linux-<arch>.deb`와 Arch Linux용 `<name>-<version>-linux-<arch>.pkg.tar.gz`는 `/opt/<slug>`에 앱, 커맨드, [커맨드](#커맨드) 링크, 데스크톱 엔트리, 아이콘을 설치하며(Arch 패키지는 `pacman -Qkk`용 `.MTREE` 포함), `<name>-<version>-linux-<arch>.AppImage`는 설치 없이 어떤 배포판에서도 실행됩니다 |

Windows 셋업과 언인스톨러는 어떤 시스템에서든 Go만으로 빌드되며 네이티브 Windows 대화 상자를 사용합니다. 앱 카탈로그의 언어 중 자체 번역이 있는 언어(간체/번체 중국어 포함)를 지원하며 시스템 UI 언어를 선택합니다. `/LANG=<LCID>`로 한 번의 실행에 사용할 언어를 고를 수 있으며, 예를 들어 간체 중국어는 `/LANG=2052`입니다. `/S`는 무인 설치 또는 제거를 수행하고, 마지막 인수로 지정한 `/D=<folder>`는 공백이 포함된 경로를 포함해 설치 폴더를 선택하며, `/RELAUNCH`는 업데이트 후 앱을 엽니다. `/D`가 없으면 업그레이드는 교체되는 기존 설치의 폴더에 설치됩니다. `-installers=false` 또는 `build.installers: false`는 패키지 파일만 빌드합니다.

인스톨러는 앱 고유의 이미지와 아이콘을 사용할 수 있으며, 지정하지 않으면 앱 아이콘이나 내장 이미지를 사용합니다:

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

배경 PNG와 함께 2배 크기 파일(예: `DMGBackground@2x.png`)을 두면 Retina 화면에서도 선명합니다. 앱 아이콘은 왼쪽에서 4분의 1 지점, Applications는 오른쪽에서 4분의 1 지점에 각각 이름이 위아래 가운데에 오도록 놓이며 내장 이미지는 그 사이에 화살표를 그립니다. 직접 만든 배경을 쓸 때는 그 자리를 비워 두세요. Linux 패키지에는 별도 이미지가 없고 앱 아이콘만 설치합니다.

Linux 패키지는 소프트웨어 센터가 앱을 나열할 때 읽는 AppStream 메타데이터(`/usr/share/metainfo/<id>.metainfo.xml`)도 설치합니다. 이는 `linux.summary`, 설정된 경우 `linux.license`, 앱 이름들로 작성되며 `linux.categories`가 비어 있으면 카테고리를 `Utility`로 둡니다. AppImage는 이를 AppDir의 `usr/share` 안에 두고, 메타데이터가 가리키는 `usr/share/applications`의 데스크톱 엔트리 링크 옆에 둡니다. 더 풍부한 메타데이터, 추가 데스크톱 엔트리, 셸 자동완성, 매뉴얼 페이지처럼 시스템이 `/usr/share`에서 읽는 파일들은 `nsgo.yaml` 기준 상대 경로로 `linux.share`가 가리키는 디렉터리에 넣으세요. `.deb`와 Arch 패키지는 그 트리를 `/usr/share` 아래에, AppImage는 AppDir의 `usr/share` 아래에 설치합니다. 그 안의 `metainfo/<id>.metainfo.xml`은 NSGo가 생성하는 파일을 대체하며, 앱의 데스크톱 엔트리나 아이콘처럼 패키지가 직접 작성하는 경로에 파일이 겹치면 빌드가 실패합니다. `resources/`의 파일은 이름과 무관하게 `/opt/<slug>`의 실행 파일 옆에 남고, 스토어 빌드의 Flatpak은 NSGo가 생성한 메타데이터만 사용합니다.

AppImage는 대부분의 배포판에 있는 FUSE가 필요하며 패키지들과 마찬가지로 시스템의 GTK 4를 사용합니다. 런타임은 사용자 캐시에 한 번만 다운로드됩니다.

AppImage는 `release.github` 또는 Git 리모트 `origin`을 사용해 최신 안정 릴리스와 현재 앱 아키텍처를 선택하는 `gh-releases-zsync` 로케이터를 임베드합니다. 각 `.AppImage`를 생성된 `.AppImage.zsync` 파일과 함께 업로드하세요. 다른 호스트를 쓰려면 `linux.appimage_update`를 HTTP range를 지원하는 안정 URL인 `zsync|https://example.com/latest.AppImage.zsync`로 설정하세요. 프리릴리스 채널용으로 `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync`도 지정할 수 있습니다. 명시적 빈 문자열을 주면 임베드된 탐색을 비활성화하며, GitHub 저장소나 설정된 로케이터가 없을 때도 비어 있습니다. `.zsync` 파일은 서명된 앱캐스트와 별개로 계속 생성됩니다.

## 커맨드

앱은 데스크톱 실행 파일 옆에 앱 데이터를 다루는 CLI 같은 커맨드라인 프로그램을 함께 배포할 수 있습니다. 각각 Go `main` 패키지에서 빌드되도록 `commands` 아래에 나열하세요:

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

이름은 영문자, 숫자, `-`, `_`만 사용할 수 있으며, 대소문자 구분 없이 앱 실행 파일, Linux 커맨드, `Uninstall`, `AppRun` 또는 다른 커맨드와 같은 이름일 수 없습니다. `macos_universal`은 앱과 마찬가지로 각 커맨드의 두 macOS 빌드를 하나로 합칩니다.

패키지는 `build.ldflags`와 `-ldflags`, 이어서 `-X` 값이 우선하는 자체 `ldflags`, 마지막으로 앱의 식별 정보 순으로 링크되므로, 커맨드도 앱과 마찬가지로 `core.App()`에서 `nsgo.yaml`의 이름, ID, 버전, 빌드 번호를 얻을 수 있습니다. `core`를 임포트하지 않는 커맨드는 앱과 커맨드 모두에 적용되는 `build`의 `-ldflags "-X main.version=1.2.0"` 같은 `-X` 플래그로 버전을 받습니다.

| 패키지 | 커맨드 |
| --- | --- |
| macOS | `Contents/MacOS` 안에 앱과 동일하게(`<id>.<command>`) 앱보다 먼저 서명됩니다. 애드혹 또는 `sign.identity`로 강화된 런타임(hardened runtime)과 타임스탬프를 붙여 서명하므로 앱 [공증](signing.md#공증)이 가능하지만 앱의 entitlement는 받지 않습니다. 디스크 이미지는 `PATH`에 아무것도 추가하지 않으며, [Homebrew cask](publishing.md#채널)가 각 커맨드를 링크하고 사용자가 직접 `/Applications/<name>.app/Contents/MacOS/<command>`를 링크할 수도 있습니다 |
| Windows | `<name>.exe` 옆에 `<command>.exe`로 위치하며 똑같이 [서명](signing.md#windows-패키지-서명)되고 인스톨러가 설치하며 언인스톨러가 제거합니다. `windows.path`를 설정하면 `windows.command_line`과 마찬가지로 인스톨러가 폴더를 사용자의 `Path`에 추가하므로 설치 후 연 콘솔에서 커맨드를 찾을 수 있습니다. 업데이트 시 이름이 바뀌거나 제외된 커맨드는 앱이 더 이상 배포하지 않는 파일과 마찬가지로 폴더에 남는데, 언인스톨러가 해당 버전이 설치한 것만 제거하기 때문입니다 |
| Linux | `/opt/<slug>`에 위치하며 `.deb`와 Arch 패키지가 소유하는 `/usr/bin/<command>` 링크를 만드므로 패키지를 제거하면 링크도 사라지고 dpkg와 pacman이 다른 패키지의 파일을 덮어쓰지 못하게 막습니다. AppImage는 앱 옆에 커맨드를 보관하며 `PATH`에는 아무것도 추가하지 않습니다 |

인스톨러, 체크섬, [업데이트](publishing.md#업데이트) 앱캐스트는 앱의 다른 파일들과 함께 커맨드도 포함하므로 업데이트 시 앱과 함께 교체됩니다. [스토어 패키지](stores.md)는 Mac App Store 샌드박스, MSIX, Flatpak이 앱 자체 실행 파일만 실행하므로 커맨드를 제외합니다.
