---
title: 미니 프로그램과 미니 게임
description: Go 앱을 WeChat, QQ, Alipay, Douyin 미니 프로그램과 미니 게임으로 빌드하고, 미리 보고 업로드하며, 호스트 API를 사용합니다.
group: 빌드와 배포
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

각 타겟은 해당 플랫폼의 개발자 도구용 프로젝트를 `dist/releases/miniprogram/<platform>`에도 생성하며, `-run`과 `dev`가 이를 엽니다. `dev`는 저장할 때마다 다시 빌드하고 도구가 리로드합니다:

| 타겟 | 플랫폼 | 도구 |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), 서비스 포트 켜기(Settings, Security) |
| `miniprogram_qq` | QQ | [QQ 개발자 도구](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | Alipay | [Alipay Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | Douyin 및 ByteDance의 기타 앱 | [Douyin 개발자 도구](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

`miniprogram.appid`는 각 플랫폼(`wechat`, `qq`, `alipay`, `douyin`)에서의 미니 프로그램 AppID를 지정합니다. 지정하지 않으면 WeChat DevTools는 테스트용(tourist) AppID로 미리보기를 열고 다른 도구들은 AppID를 묻습니다. WeChat에서는 `-run`과 매 `dev` 리빌드가 CLI를 통해 프로젝트를 닫고 자동으로 다시 열어 DevTools가 새 파일을 컴파일하도록 합니다. 이는 DevTools 2.01.2510290에서 확인되었습니다. 플랫폼 내비게이션 바는 앱의 제목을 표시하며, `custom_navigation`을 켜면 앱이 페이지를 가득 채우고 안전 영역(safe area)이 메뉴 버튼을 피하도록 해 줍니다. 앱은 웹의 `--nsgo-os`처럼 `Env.Simulated`가 true인 상태로 폰의 OS를 읽으며, 시스템 헤더가 대체하지 않으므로 스택 페이지들은 자체 `Header`를 표시합니다. QQ, Alipay, Douyin은 아직 해당 도구에서 테스트되지 않았으며, Alipay는 아직 앱을 통한 뒤로 가기, 키프레임, 키보드 높이를 지원하지 않습니다.

미니 프로그램은 실험적 기능입니다. 미니 프로그램은 Go 앱만 실행하며, 플랫폼들은 압축된 앱 모듈 크기를 2 MB로 제한합니다. `base`를 사용한 몇 개 화면짜리 앱은 `examples/gallery-miniprogram`처럼 들어가지만 `ui` 컨트롤을 쓴 앱은 아직 용량에 맞지 않으며, 초과 시 `build`가 안내합니다. 셰이더는 아무것도 그리지 않으며 웹 뷰, 비디오, 네이티브 컴포넌트, 앱 폰트 파일은 아직 표시되지 않습니다.
