---
title: 변경 보내기
description: "NSGo 풀 리퀘스트에 필요한 것: 모든 백엔드, 테스트, 문서, 변경 기록."
group: 기여하기
order: 112
---

## 시작하기 전에

수정보다 큰 것은 먼저 issue나 discussion을 열어 설계에 합의하세요. 열린 질문은 [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions)에서 정합니다.

## 모든 백엔드

한 백엔드의 변경은 대개 다른 백엔드에도 필요합니다. 모든 타깃에서 하거나 [로드맵](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)에 빈틈을 기록하세요.

## 검사

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

변경에 테스트를 더하고, 닿은 플랫폼에서 [갤러리](../contributing.md#갤러리)를 실행하세요. `gofmt`로 정리합니다. 정리되지 않은 파일이 있으면 CI가 실패합니다.

## 풀 리퀘스트

1. `fix(linux): keep the caret after a paste`처럼 Conventional Commit 형식으로 제목을 답니다. 스쿼시 커밋의 제목이 됩니다.
2. 템플릿을 채웁니다: 닿은 타깃, 변경 전후 스크린샷, 실행한 검사.
3. `Local CI` 블록을 채웁니다: 푸시한 커밋, 기반이 된 `main`, 각 명령과 `→ N` 형식의 종료 코드, 결과, 로컬 실행이 다루지 못하는 것.

봇이 그 블록으로 `local-ci-pass`, `local-ci-fail`, `local-ci-skipped` 레이블을 답니다. 병합은 필수 검사가 결정합니다.

## 문서와 변경 기록

- 사실이 바뀐 문서를 업데이트하세요. NSGo의 작동 방식은 `docs/architecture/`, 앱의 사용법은 `docs/public/`입니다([문서와 웹사이트](docs.md)).
- `README.md`와 `docs/readme/README.zh-CN.md`의 내용을 맞추세요.
- 사용자에게 보이는 변경은 `(#12 by @you)`처럼 한 줄로, `changelog.d/`의 별도 파일에 `### Fixed` 같은 제목 아래 적습니다([형식](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)).
- 앱이 코드를 고쳐야 하는 변경은 `### Breaking` 아래에 업데이트 방법과 함께 적습니다.
