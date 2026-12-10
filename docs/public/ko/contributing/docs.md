---
title: 문서와 웹사이트
description: 문서 페이지를 쓰고 번역하며, 웹사이트를 실행하고, 에이전트의 스킬을 최신으로 유지합니다.
group: 기여하기
order: 113
---

## 페이지

이 문서는 `docs/public/`의 Markdown이며 GitHub에서도 그대로 읽힙니다. 각 언어 폴더는 `en/`과 경로가 같고, 번역이 없는 페이지는 안내와 함께 영어 페이지를 보여 줍니다. 각 페이지는 front matter로 시작합니다.

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group`은 페이지의 언어로 쓴 사이드바 그룹이고, `order`가 위치를 정합니다. 그룹은 독자의 길을 따릅니다. 튜토리얼, 핵심 개념, 컴포넌트, 툴체인, 플랫폼 기능, 빌드와 배포, 그리고 컴포넌트 작성과 기여하기입니다. 그룹이 없는 페이지(소개 등)는 그 앞에 옵니다.
- 레이아웃이 제목과 설명을 보여 주므로 본문은 `##`부터 시작합니다.

페이지 사이는 상대 `.md` 링크로 잇고(`[Testing](testing.md#run-on-a-platform)`), 사이트가 URL로 바꿉니다. 각 페이지는 질문 하나에 답하며, NSGo의 내부 작동은 `docs/architecture/`에 둡니다.

## 페이지 쓰기

독자는 눈앞의 작업을 위해 훑어보므로, 페이지는 대부분에게 필요한 것부터 시작하고 나머지는 뒤로 미룹니다.

1. **흔한 경우를 먼저**. 한두 문장의 맥락 뒤에 동작하는 가장 짧은 명령이나 코드를 둡니다. 실험적인 것이나 필요한 전제는 여기서 밝힙니다.
2. **절 하나에 작업 하나**. 각 `##`에 독자가 하려는 일("미리보기와 업로드")의 이름을 붙이고, 무엇을 하는지 한 문장, 코드, 짧은 목록 순으로 둡니다.
3. **줄글보다 표와 목록**. 옵션, 플랫폼, 제한, 어디서 무엇이 되는지에 씁니다. 한 문단에 생각 하나를 몇 문장으로.
4. **짧고 쉽게**. 짧은 문장과 일상 언어로 쓰고, 독자가 아쉬워하지 않을 것은 뺍니다. 도구의 판단 방식, 시간 제한, 드문 경우는 `docs/architecture/`, 코드 주석, 스킬에 둡니다.

독자가 따로 찾는 두 가지를 다루는 페이지는 미니 프로그램과 미니 게임처럼 나눕니다. 다른 페이지, 스킬, README가 링크하는 제목은 남겨 두세요.

## 웹사이트

nsgo.dev의 소스는 [nsgo-website](https://github.com/nsgo-dev/nsgo-website)에 있으며, 빌드할 때 이 저장소의 `docs/public/`, `benchmark/results/`, `examples/gallery`, `examples/previews`를 읽습니다. 여기에 변경을 병합해도 게시되지 않으며, 메인테이너가 [Website workflow](https://github.com/nsgo-dev/nsgo-website/actions/workflows/website.yml)를 직접 실행합니다. 사이트를 직접 실행하려면 [Bun](https://bun.com) 1.4 이상이 필요합니다.

```sh
git clone https://github.com/nsgo-dev/nsgo-website
cd nsgo-website/source
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

`NSGO_WEBSITE_REPOS`를 체크아웃이 `<folder>/nsgo-dev/nsgo`로 들어 있는 폴더로 설정하면 `main` 대신 자신의 변경을 볼 수 있습니다. 사이트를 빌드하고 게시하는 방법은 사이트의 [README](https://github.com/nsgo-dev/nsgo-website#readme)에 있습니다.

## 에이전트용

웹사이트는 영어 페이지를 언어 모델용으로도 게시합니다. `/llms.txt`가 나열하고, `/llms-full.txt`가 모두를, `/docs/<page>.md`가 한 페이지를 절대 링크와 코드 블록 표시 없이 담습니다([`llms.ts`](https://github.com/nsgo-dev/nsgo-website/blob/main/source/src/lib/llms.ts)). 페이지를 따라가므로 별도 단계가 없습니다.

`skills/nsgo/`는 에이전트가 `bunx skills add nsgo-dev/nsgo`로 설치하는 스킬입니다. 앱이 따르는 규칙인 `SKILL.md`와 필요할 때 읽는 `references/`가 있습니다. 앱 작성법, 도구 명령, 테스트, 패키징이 바뀌면 문서와 같은 변경에서 스킬도 바꾸세요. 에이전트가 따라야 할 것만 두고 나머지는 문서로 연결합니다. `go tool nsgo test -run TestSkills .`가 front matter, 링크, 언급한 NSGo 이름을 확인합니다.
