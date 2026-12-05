---
title: HarmonyOS
description: HarmonyOS용 Go 앱을 빌드하고 HAP에 서명합니다.
group: 빌드와 배포
order: 91
---

실험적입니다. 앱은 WebAssembly로 실행되고 ArkUI가 뷰를 그리므로 텍스트, 필드, 스크롤이 시스템의 것입니다.

## 실행

```sh
nsgo build -target harmonyos -run
```

`.hap`을 `dist/releases`에 쓰고, `PATH`에 `hdc`가 있으면 연결된 기기나 에뮬레이터에 설치해 시작합니다. `nsgo test -target harmonyos`는 에뮬레이터에서 테스트를 실행합니다.

- 앱의 `id`를 번들 이름으로 쓰려면 `hvigorw`를 `PATH`에 두고 `OHOS_BASE_SDK_HOME`을 API 26의 OpenHarmony SDK로 정합니다. SDK가 없으면 `build.harmonyos_bundles`가 id를 채웁니다.
- `harmonyos.permissions`는 앱이 요청하는 `MICROPHONE` 같은 권한을 나열합니다.
- [아키텍처 노트](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md)에 ArkUI가 그리는 것이 있습니다.

## 서명된 HAP

에뮬레이터는 서명 없는 HAP을 설치할 수 있지만, 휴대폰은 AppGallery Connect 자료로 서명해야 합니다([Huawei 안내](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)).

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

`NSGO_HARMONY_KEYSTORE_PASSWORD`와 `NSGO_HARMONY_KEY_PASSWORD`를 설정합니다. 서명에는 SDK, `hvigorw`, Java가 필요합니다. `nsgo doctor`가 설정을 확인합니다.
