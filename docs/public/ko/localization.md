---
title: 지역화
description: 앱의 메시지를 번역하고 표시 언어를 따릅니다.
group: 핵심 개념
order: 33
---

## 메시지

`nsgo.yaml` 옆의 `locales/`에 언어별 YAML 파일을 ICU MessageFormat으로 둡니다.

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`, `build`, `test`는 각 메시지를 Go 함수로 만듭니다. 예를 들어 `locales.Greeting(cx, "Ada")`는 앱 언어의 변화를 따릅니다. `nsgo i18n`은 이 단계만 수행합니다.

- 메시지는 복수형, 숫자, 날짜를 형식화합니다: `{d, date, medium}`.
- `description`은 번역자를 위한 설명입니다.
- `appName`은 언어별 앱 이름입니다. `NSCameraUsageDescription` 같은 키는 그 권한 설명을 번역합니다([권한](permissions.md#사용-목적-설명)).

## 언어

`cx.SetLocale("de")`로 언어를 고르면, 오른쪽에서 왼쪽 언어는 레이아웃이 뒤집힙니다. `cx.SetLocale("")`는 다시 시스템을 따릅니다.

번역되지 않았거나 잘린 글자를 찾으려면 가짜 로캘로 실행합니다.

```sh
nsgo dev -lang en-XA
```

모든 빌드가 `--nsgo-lang=en-XA`도 받습니다.

## 주, 시간, 단위

`i18n.Regional(cx)`는 사용자의 한 주 시작 요일, 12/24시간제, 단위를 알려 줍니다. 날짜 선택기와 시간 필드가 이를 따릅니다. `i18n.RegionalOf(lang)`는 언어별 기본값과 달력을 만들 월·요일 이름을 줍니다.

## NSGo 자체의 문구

NSGo의 컴포넌트는 이미 번역되어 있습니다. 다른 언어에는 `github.com/nsgo-dev/nsgo/base/locales`처럼 패키지 이름의 키를 파일에 추가하고 그 메시지를 씁니다. 의존성에 앱의 언어가 없으면 `nsgo`가 경고하며, `nsgo.yaml`의 `i18n: { coverage: off }`로 끌 수 있습니다.
