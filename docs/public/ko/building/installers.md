---
title: 설치 프로그램
description: 디스크 이미지, Windows 설치 프로그램, Linux 패키지, 그리고 앱과 함께 배포하는 명령줄 프로그램.
group: 빌드와 배포
order: 83
---

## build가 만드는 것

데스크톱 타깃에서 `build`는 설치 프로그램을 `dist/releases`에 씁니다.

| 시스템 | 설치 프로그램 |
| --- | --- |
| macOS | 앱을 응용 프로그램으로 끌어다 놓는 `.dmg`. 서명과 [공증](signing.md#공증) 완료 |
| Windows | 사용자 단위로 설치하며 시작 메뉴 바로 가기와 제거 프로그램이 있는 `-setup.exe`. 설정하면 [서명](signing.md#windows-패키지-서명)됩니다 |
| Linux | `/opt/<slug>`에 설치하는 `.deb`와 Arch `.pkg.tar.gz`, 어떤 배포판에서도 실행되는 `.AppImage` |

- `build.installers: false`(또는 `-installers=false`)는 설치 프로그램을 건너뛰고, `build.skip_installers: [macos]`는 디스크 이미지 마운트가 실패하는 헤드리스 Mac 등에서 한 시스템을 건너뜁니다.
- Windows 설치 프로그램은 Go만으로 빌드되고, 앱의 언어를 쓰며, `/S`로 조용히 설치하고 `/D=<folder>`로 폴더를 정합니다.
- AppImage에는 FUSE가 필요하고 AppImageUpdate용 업데이트 정보를 담습니다. `.zsync`도 함께 올리세요. `linux.appimage_update`로 다른 곳을 가리킬 수 있습니다.

## 그림과 메타데이터

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

- 배경 그림에 `@2x` 버전을 두면 Retina에서 선명합니다. 왼쪽 4분의 1에 앱 아이콘, 오른쪽 4분의 1에 응용 프로그램이 오니 자리를 비워 두세요.
- Linux 패키지는 `linux.summary`와 `linux.license`로 AppStream 메타데이터를 써서 소프트웨어 센터에 실립니다. `linux.share`의 파일은 셸 완성 등으로 `/usr/share` 아래에 설치됩니다.

## 명령

앱과 함께 명령줄 프로그램을 배포합니다. 각각 Go main 패키지로 빌드합니다.

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

| 시스템 | 위치 |
| --- | --- |
| macOS | `Contents/MacOS`에 서명해 두며, Homebrew cask가 `PATH`로 연결합니다 |
| Windows | `.exe` 옆. `windows.path`는 폴더를 사용자의 `Path`에 더합니다 |
| Linux | `/opt/<slug>`에 두고, `.deb`와 Arch 패키지가 `/usr/bin`에서 연결합니다 |

`core.App()`은 명령에 앱의 이름과 버전을 줍니다. 업데이트는 앱과 함께 명령을 바꿉니다. 스토어 패키지에는 명령이 들어가지 않습니다.
