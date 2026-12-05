---
title: 서명과 공증
description: 모든 플랫폼의 패키지에 서명하고, Windows 다운로드에 서명하고, Mac 앱을 공증합니다.
group: 빌드와 배포
order: 84
---

## 서명

`nsgo.yaml`에 서명 파일을 지정합니다.

```yaml
sign:
  identity: "Apple Development: you@example.com (ABCDE12345)"  # signs the macOS app, else ad hoc
  profile: assets/AppStore.mobileprovision  # signs the IPA
  keystore: assets/release.p12              # signs APKs, with key_alias
  certificate: assets/codesign.pfx          # signs the Windows app and its installer
  # widgets_profile: assets/Widgets.mobileprovision  # the iOS extension's profile; use a macOS profile for a Mac App Store build
  # share_profile: assets/Share.mobileprovision      # signs the IPA's share extension
  # clip_profile: assets/Clip.mobileprovision        # signs the IPA's App Clip
```

- 비밀번호는 환경 변수 `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD`, `NSGO_CERTIFICATE_PASSWORD`에서 옵니다.
- `-team`은 iPhone 빌드에 서명하고, `-profile`, `-macos-profile` 등 `-…-profile` 플래그는 프로필을 덮어씁니다.
- Apple Watch 앱은 워치 전용 IPA로 빌드됩니다. `sign.watch_profile`로 워치 앱에 전용 프로필을 주거나 와일드카드 프로필을 쓰세요.

## Windows 패키지 서명

`sign.certificate`(`.pfx`)는 실행 파일, 그 라이브러리, 설치 프로그램, MSIX에 서명합니다. 서명은 Go로 하므로 Mac에서 Windows SDK 없이 Windows 빌드에 서명합니다.

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

하드웨어 토큰이나 클라우드의 인증서는 `%1`이 대상 파일인 자신의 명령으로 서명합니다.

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

서명은 게시자를 증명하지만, [SmartScreen 평판](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation)은 따로 쌓입니다.

## 공증

공증된 Mac 앱은 Gatekeeper 경고 없이 열립니다. 먼저 자격 증명을 한 번 저장합니다.

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

그다음 Developer ID로 서명하고 자격 증명을 지정합니다.

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build`는 Hardened Runtime으로 서명하고, 디스크 이미지를 제출하고, 몇 분 기다려 티켓을 스테이플합니다. CI에서는 대신 App Store Connect API 키의 `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`를 설정합니다. `apple.info`의 사용 목적 설명(마이크 등)이 Hardened Runtime에 필요한 권한을 더합니다.
