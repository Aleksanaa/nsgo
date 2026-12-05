---
title: 확장과 플러그인
description: nsgo에 명령을 더하고, 플러그인으로 빌드에 참여하고, 모듈이 고정한 nsgo를 실행합니다.
group: 툴체인
order: 60
---

## 확장

`X`가 내장 명령이 아니면, git과 cargo처럼 `nsgo X`는 확장을 실행합니다.

1. 모듈 `go.mod`에 있는 `X` 또는 `nsgo-X`라는 도구(요구된 버전).
2. 없으면 `PATH`의 `nsgo-X` 프로그램.

라이브러리는 명령 이름의 Go main 패키지로 확장을 제공합니다. 앱은 `go get -tool example.com/maps/cmd/maps@latest`로 추가하고 `nsgo maps`를 실행합니다. `nsgo help`는 찾은 확장을 나열합니다.

## 플러그인

플러그인은 `nsgo build`, `dev`, `check`, `test`에 참여해, 빌드에 파일을 더하고, 자기 파일을 다시 불러오고, 검사와 테스트를 더할 수 있습니다. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)가 그 예입니다. 모듈에 추가하고 `nsgo.yaml`에서 켭니다.

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default`는 한 번의 실행에만 설정을 바꿉니다. 플러그인은 `toolplugin` 패키지로 쓰며, 그 `Handle`이 `nsgo`의 JSON 요청에 답합니다.

## 모듈의 nsgo

`go.mod`가 프로젝트의 NSGo를 고정합니다. 프로젝트 안에서는 다른 버전의 `nsgo`를 설치했어도 고정된 버전이 실행되므로 모두 같은 결과로 빌드합니다. `nsgo version`으로 어느 것이 실행됐는지 압니다. `NSGO_NO_DELEGATE=1`은 설치한 것을 실행합니다.
