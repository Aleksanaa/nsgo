---
title: 게시와 업데이트
description: GitHub와 itch.io에 게시하고, 채널과 단계적 배포로 앱을 스스로 업데이트하게 합니다.
group: 빌드와 배포
order: 86
---

## GitHub에 게시

데스크톱 빌드는 `dist/releases`에 `install.sh`와 `install.ps1`을 씁니다. 이것들은 `release.github`의 GitHub 저장소(또는 Git 원격 `origin`)에서 설치합니다. 릴리스 파일을 올립니다.

```sh
gh release create v1.2.0 dist/releases/*.*
```

사용자는 한 줄로 설치하고 업데이트하며, 빌드가 그 줄을 출력합니다.

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

스크립트는 체크섬을 확인한 뒤 디스크 이미지, Linux 패키지 관리자, 조용한 Windows 설치 프로그램을 씁니다. `HELLO_VERSION=1.1.0`(앱 이름을 대문자로)으로 릴리스를 고릅니다.

## itch.io에 게시

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

`BUTLER_API_KEY`를 설정하고 빌드해 올립니다.

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

웹을 처음 올린 뒤 itch.io에서 게임 종류를 HTML로 정하세요([Butler](https://itch.io/docs/butler/pushing.html)).

## 업데이트

`updates`는 앱을 각 플랫폼의 방식으로 스스로 업데이트하게 합니다.

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. `nsgo keygen`을 실행합니다. 공개 키는 `updates.key`로 커밋하고, 비밀 키는 CI 시크릿처럼 릴리스를 빌드하는 곳의 `NSGO_UPDATES_KEY`에 둡니다.
2. 직접 배포 빌드마다 설치 프로그램에 서명하고 [Sparkle](https://sparkle-project.org) 형식의 피드 `appcast-<target>.xml`을 씁니다. 설치 프로그램과 함께 올리세요.
3. `-release-notes notes.md`는 업데이트 안내에 릴리스 노트를 넣습니다.

| 플랫폼 | 업데이트 방식 |
| --- | --- |
| macOS | Sparkle이 새 디스크 이미지를 내려받아 확인하고 설치하며, 앱 메뉴에 "업데이트 확인…"이 생깁니다 |
| Windows | WinSparkle이 새 설치 프로그램을 조용히 실행합니다 |
| Linux, Android | 앱이 패키지를 내려받아 확인하고, 사용자 동의를 받아 설치합니다 |
| iOS | App Store가 업데이트합니다 |
| 웹 | `updater.Check`가 새 버전으로 다시 불러오기를 권합니다 |

### 릴리스 채널과 단계적 배포

- `-release-channel beta`는 `updater.SetChannel(cx, "beta")`로 참여한 사용자에게만 릴리스를 줍니다. 채널 항목을 합친 `feed`를 관리하세요.
- `-phased-rollout 24h`는 매일 사용자의 7분의 1씩 넓히며, 수동 확인은 바로 받습니다. Windows에는 단계적 배포가 없습니다.

### 채널

채널은 누가 앱을 업데이트할지 정합니다. `-channel`은 `updates.channel`을 덮어씁니다.

| 채널 | 용도 | 업데이트 |
| --- | --- | --- |
| `direct` | GitHub, 자신의 웹사이트, Homebrew, winget | 앱이 스스로 업데이트 |
| `store` | 앱 스토어와 Flathub | 스토어가 업데이트([스토어 패키지](stores.md)) |
| `steam` | Steam | Steam이 업데이트([디포](stores.md#steam-디포)) |
| `none` | Linux 배포판과 다시 패키징하는 사람 | 아무것도 안 함 |

직접 배포 빌드를 스토어에 올리지 마세요. 직접 배포 릴리스는 `dist/releases`에 Homebrew cask와 winget 매니페스트도 씁니다. 스토어, Flatpak, TestFlight가 설치한 앱은 업데이트를 그쪽에 맡깁니다.

### 앱에서 확인

- `updater.Check(cx)`는 메뉴 항목처럼 지금 확인하고, `updater.CheckInBackground(cx)`는 새것이 있을 때만 알리고, `updater.CheckDaily(cx)`는 하루 한 번까지입니다.
- `updater.Status(cx)`는 Linux와 Android의 다운로드 진행률을 포함해 상태를 따릅니다.
- `updater.SetAutomaticChecks`와 `updater.SetChannel`은 사용자의 선택을 저장합니다.
- `updater.CapabilityOf(cx)`는 네트워크 요청 없이 이 사본의 업데이트 방식을 알려 줍니다.

개발 빌드는 업데이트되지 않습니다.
