---
title: Signing and notarizing
description: Sign packages for every platform, sign Windows downloads and notarize Mac apps.
group: Build and release
order: 84
---

## Signing

Name your signing files in `nsgo.yaml`:

```yaml
sign:
  identity: "Apple Development: you@example.com (ABCDE12345)"  # signs the macOS app, else ad hoc
  profile: assets/AppStore.mobileprovision  # signs the iOS, tvOS or watchOS stub IPA
  keystore: assets/release.p12              # signs APKs, with key_alias
  certificate: assets/codesign.pfx          # signs the Windows app and its installer
  # watch_profile: assets/Watch.mobileprovision      # signs <id>.watchkitapp inside a watch-only IPA (optional with a wildcard profile)
  # widgets_profile: assets/Widgets.mobileprovision  # the iOS extension's profile; use a macOS profile for a Mac App Store build
  # share_profile: assets/Share.mobileprovision      # signs the IPA's share extension
  # clip_profile: assets/Clip.mobileprovision        # signs the IPA's App Clip
  # quicklook_profile: assets/QuickLook.provisionprofile  # signs the Mac App Store QuickLook preview extension
  # quicklook_thumbnail_profile: assets/Thumbnail.provisionprofile  # signs the Mac App Store QuickLook thumbnail extension
```

- Passwords come from the environment: `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD` and `NSGO_CERTIFICATE_PASSWORD`.
- `-team` signs an iPhone build; `-profile`, `-macos-profile` and the other `-…-profile` flags override the profiles.
- iOS, tvOS, watchOS and their extensions sign with explicit `keychain-access-groups` (`<TEAM>.<bundle id>` by default, plus any entries in `apple.keychain_access_groups`), never copying a provisioning profile's `<TEAM>.*` wildcard; development builds signed through Xcode and distribution IPAs signed with a profile claim the same groups, validated against the profile.
- An Apple Watch app builds as a watch-only IPA; give the watch app its own profile with `sign.watch_profile`, or use a wildcard profile.

## Sign Windows packages

`sign.certificate`, a `.pfx`, signs the executable, its libraries, the installer and the MSIX. Signing runs in Go, so a Mac signs Windows builds without the Windows SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

A certificate on a hardware token or cloud service signs through your own command, where `%1` is the file:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

Signing proves the publisher; [SmartScreen reputation](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) builds separately.

## Notarize

Notarized Mac apps open without Gatekeeper's warning. Store your credentials once:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

Then sign with a Developer ID and name them:

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` signs with the hardened runtime, submits the disk image, waits a few minutes and staples the ticket. In CI, set `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` and `NSGO_NOTARY_ISSUER` from an App Store Connect API key instead. Usage descriptions in `apple.info`, such as the microphone's, add the entitlements the hardened runtime needs.
