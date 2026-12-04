---
title: HarmonyOS
description: Go 앱의 HarmonyOS 미리보기를 빌드하고 HAP에 서명합니다.
group: 빌드와 배포
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos`는 `dist/releases`에 `<name>-<version>-harmonyos.hap`을 생성합니다. 엔진은 ArkWeb 안에서 WebAssembly로 실행되고, ArkTS 호스트가 마운트된 내용을 ArkUI 뷰로 그리므로 텍스트, 입력 필드, 스크롤, 다이얼로그가 시스템 자체 컴포넌트로 동작합니다. `PATH`에 `hdc`가 있으면 `-run`이 연결된 기기나 에뮬레이터에 HAP를 설치하고 실행하며, `nsgo test -target harmonyos`는 별도의 `.nsgotest` 번들 ID로 에뮬레이터에서 서명되지 않은 HAP로 앱 테스트를 실행한 뒤 설치된 앱을 유지하기 위해 해당 테스트 HAP를 삭제합니다.

템플릿에서 ArkTS 호스트를 컴파일하고 앱의 `id`를 번들 이름으로 사용하려면 `PATH`에 `hvigorw`를 추가하고 `OHOS_BASE_SDK_HOME`을 템플릿의 컴파일 및 타겟 SDK 버전인 API 26(`26.0.0`)의 OpenHarmony SDK로 설정하세요. `build.harmonyos_bundles`는 기본값인 `auto`, SDK가 필요한 `exact`, 또는 커밋된 호스트의 고정 길이에 맞춰 id를 패딩해 SDK 없이도 동작하는 `padded` 중 하나를 선택합니다. 타겟 테스트도 같은 설정을 사용하며 어떤 호스트를 패키징했는지 출력합니다. `harmonyos.permissions`는 `MICROPHONE`, `CAMERA`처럼 앱이 요청할 `ohos.permission` 이름을 나열하고, `widget.title`은 홈 화면 카드에 표시될 제목입니다.

HarmonyOS는 프리뷰 단계입니다. 에뮬레이터는 서명되지 않은 HAP를 설치할 수 있습니다. [아키텍처 노트](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md)에 프리뷰가 그리는 ArkUI 기능 목록이 있습니다.

## 서명된 HAP

AppGallery Connect 자료로 HAP에 서명하려면 `harmonyos.signing`을 설정하세요. Huawei 휴대폰에 직접 설치하려면 해당 기기용 디버그 인증서와 프로필이 필요하며, 배포에는 릴리스 자료를 사용하세요. [Huawei 서명 가이드](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

경로는 `nsgo.yaml` 기준 상대 경로입니다. 환경 변수에 `NSGO_HARMONY_KEYSTORE_PASSWORD`와 `NSGO_HARMONY_KEY_PASSWORD`를 설정하세요. 서명에는 SDK의 `hap-sign-tool.jar`와 `JAVA_HOME` 또는 `PATH`의 Java를 사용합니다. 빌드는 프로필 번들 이름과 일치시키기 위해 앱의 정확한 `id`를 유지하므로, 서명 시에는 `auto` 모드에서도 SDK와 `hvigorw`가 필요합니다. 앱 디렉터리에서 `go tool nsgo doctor`를 실행하면 비밀번호 없이도 서명 구성과 프로필 번들 이름을 검사합니다. `build -run`은 서명된 HAP를 `hdc`에 전달합니다.
