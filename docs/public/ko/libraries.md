---
title: 라이브러리
description: nsgo add와 nsgo remove로 Go 라이브러리를 추가하고 제거합니다.
group: 툴체인
order: 57
---

## 라이브러리 추가

`nsgo add`는 계획을 먼저 보여 주는 `go get`입니다.

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

계획에는 각 모듈의 버전, 소유자, 라이선스, 네이티브 라이브러리, 그리고 `go.mod`와 `go.sum`에 들어갈 줄이 나옵니다.

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- 쓰기 전에 묻고, `-y`는 묻지 않고 적용합니다.
- `media` 같은 짧은 이름은 NSGo의 내장 인덱스에서 찾습니다.
- 앱의 `licenses` 정책에 맞지 않는 라이선스의 라이브러리, 더 새 Go가 필요한 라이브러리, NSGo를 정식 릴리스에서 벗어나게 하는 변경은 거부합니다.
- 중단되면 아무것도 쓰지 않습니다.

### 사용자 정의 레지스트리

팀의 라이브러리에 `nsgo.yaml`로 이름을 붙입니다.

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # resolve chart in @acme; bare names never check custom registries
nsgo add @acme/chart@v1.3.0          # pin a specific version
nsgo add -list                       # list NSGo's index and every configured registry's items (with their @prefix)
nsgo add -list @acme charts          # filter one registry by words across name, description and tags
```

레지스트리는 `items`가 있는 YAML 파일이며, 각 항목에 `name`, `module`, `description`, `license`가 있습니다. 원격 레지스트리는 오프라인용으로 캐시됩니다.

## 라이브러리 제거

아무것도 임포트하지 않게 되면 제거합니다.

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

`go mod tidy` 결과를 미리 보여 주고, 아직 임포트하는 패키지가 있으면 거부합니다.

## Go 패키지의 네이티브 코드

앱은 cgo 없이 빌드합니다. 네이티브 라이브러리가 필요한 라이브러리는 `nsgo-natives.yaml`로 미리 빌드한 파일을 함께 배포하며, NSGo가 복사, 서명, 패키징하므로 앱 작성자는 따로 할 일이 없습니다([네이티브 라이브러리](native-libraries.md)).
