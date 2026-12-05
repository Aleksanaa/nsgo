---
title: 컴포넌트 복사
description: nsgo add로 chat, file-picker 같은 컴포넌트를 앱에 복사하고 최신으로 유지합니다.
group: 컴포넌트
order: 53
---

컴포넌트를 설정만이 아니라 바꿔야 할 때는 앱에 복사하세요. 복사본은 이제 여러분의 Go 코드입니다.

## 복사하기

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

NSGo의 복사 가능한 컴포넌트는 `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor`, `terminal`입니다. 어떤 모듈이든 `nsgo-module.yaml`에 자기 컴포넌트를 선언할 수 있고, `nsgo add <module>#<component>`로 복사합니다.

복사본은 `nsgo.yaml` 옆의 `components/<package>`에 갑니다. `nsgo.yaml`에서 폴더를 바꿀 수 있습니다.

```yaml
components:
  dir: ui/components
```

`nsgo add`는 쓰기 전에 계획을 보여 줍니다. 다운로드를 검증하고, 위험한 코드를 거부하고, 임포트를 복사본 경로로 고치고, 번역을 만들고, 필요한 것을 `go.mod`에 더합니다.

## 바꾼 것 보기

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

각 복사본에는 출처를 기록한 `nsgo-copy.yaml`이 있고, `nsgo diff`가 이것과 비교합니다.

## 복사본 업데이트

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add`는 여러분의 편집을 지킵니다. 작성자만 바꾼 파일은 업데이트되고, 여러분만 바꾼 파일은 그대로입니다. 둘 다 같은 파일을 바꿨다면 아무것도 쓰지 않고 멈추므로, 편집을 직접 옮깁니다.

1. `nsgo diff chat > chat.patch`로 편집을 저장합니다.
2. 충돌한 파일의 편집을 되돌립니다.
3. `nsgo add chat@v0.5.0`으로 새 버전을 가져옵니다.
4. `chat.patch`를 다시 적용하고 `nsgo diff chat`과 `nsgo check`를 실행합니다.

## NSGo를 업그레이드할 때

NSGo가 API를 바꾸면 복사본이 컴파일되지 않을 수 있습니다. 업그레이드가 복사본을 깨뜨리면 `nsgo add`가 미리 경고합니다. 복사본 버전이 `go.mod`가 요구하는 것과 다르면 `nsgo check`가 경고하고, 빌드에 실패하면 어떤 복사본인지와 업데이트 명령을 알려 줍니다.

## 라이선스

라이선스 파일은 복사본과 함께 가고, `nsgo build`는 `THIRD_PARTY_NOTICES.txt`에 복사본을 적습니다. `chat` 같은 Apache-2.0 컴포넌트는 바꾼 파일에 표시하세요. `nsgo diff -stat`이 목록을 보여 줍니다.
