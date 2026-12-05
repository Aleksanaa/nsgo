---
title: Assinatura e notarização
description: Assine pacotes para cada plataforma, assine downloads do Windows e notarize apps de Mac.
group: Compilação e publicação
order: 84
---

## Assinatura

Nomeie seus arquivos de assinatura no `nsgo.yaml`:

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

- As senhas vêm do ambiente: `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD` e `NSGO_CERTIFICATE_PASSWORD`.
- `-team` assina um build de iPhone; `-profile`, `-macos-profile` e as outras flags `-…-profile` substituem os perfis.
- Um app de Apple Watch compila como IPA só para o relógio; dê ao app do relógio seu próprio perfil com `sign.watch_profile`, ou use um perfil curinga.

## Assinar pacotes do Windows

`sign.certificate`, um `.pfx`, assina o executável, suas bibliotecas, o instalador e o MSIX. A assinatura roda em Go, então um Mac assina builds do Windows sem o SDK do Windows:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

Um certificado em um token físico ou serviço de nuvem assina pelo seu próprio comando, onde `%1` é o arquivo:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

A assinatura comprova o editor; a [reputação do SmartScreen](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) se constrói à parte.

## Notarizar

Apps de Mac notarizados abrem sem o aviso do Gatekeeper. Guarde suas credenciais uma vez:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

Depois assine com um Developer ID e nomeie-as:

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` assina com o runtime reforçado, envia a imagem de disco, espera alguns minutos e grampeia o ticket. Na CI, defina `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` e `NSGO_NOTARY_ISSUER` a partir de uma chave de API do App Store Connect. As descrições de uso em `apple.info`, como a do microfone, adicionam os entitlements de que o runtime reforçado precisa.
