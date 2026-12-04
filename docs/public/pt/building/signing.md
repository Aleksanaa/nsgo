---
title: Assinatura e notarização
description: Assine pacotes de cada plataforma, assine downloads do Windows com Authenticode e notarize apps para Mac.
group: Compilação e publicação
order: 34
---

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

As senhas do keystore vêm de `NSGO_KEYSTORE_PASSWORD` e `NSGO_KEY_PASSWORD`. `-team` assina o pacote do iPhone. `-profile`, `-widgets-profile`, `-share-profile`, `-clip-profile` e `-macos-profile` substituem os perfis de provisionamento do aplicativo, da extensão de widget, da extensão de compartilhamento, do App Clip e da Mac App Store pela linha de comando. `-installer` substitui a identidade Mac Installer Distribution.

## Assinar pacotes Windows

O Authenticode identifica o publicador de um download Windows; o [SmartScreen verifica sua reputação separadamente](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation). `sign.certificate`, um `.pfx`, assina o executável, o companheiro de comando, os programas e bibliotecas que os recursos do aplicativo trazem, o instalador com seu desinstalador e o MSIX compilado para o canal Store; sua senha vem de `NSGO_CERTIFICATE_PASSWORD`. As assinaturas são feitas em Go, como o `signtool` as faz, de modo que um Mac as assina sem o Windows SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

`sign.timestamp_url` usa por padrão o da DigiCert, e `none` deixa as assinaturas sem carimbo de data/hora, fazendo com que percam a validade quando o certificado expirar. Um certificado em um token de hardware ou em um serviço na nuvem assina por meio de um comando próprio, no qual `%1` é o arquivo a assinar e que a compilação executa para cada arquivo acima:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

`build` para se o comando tiver sucesso mas deixar o executável do aplicativo, o companheiro de comando, um recurso PE ou o executável de instalação sem uma assinatura Authenticode incorporada.

O desinstalador dentro do instalador é assinado antes de ser incorporado, com o mesmo `sign.certificate` ou `sign.sign_command` do aplicativo e do instalador. `-certificate`, `-sign-command` e `-timestamp-url` definem essas opções pela linha de comando.

## Autenticar (Notarize)

Aplicativos baixados em um Mac abrem sem o aviso do Gatekeeper depois que a Apple os autentica. Assine com um Developer ID e nomeie as credenciais que o `notarytool` guarda no seu keychain:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` então assina com o hardened runtime, envia a imagem de disco, aguarda o veredito da Apple — alguns minutos — e grampeia (staples) o tíquete na imagem e no aplicativo; uma rejeição imprime o log da Apple. No CI, `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` e `NSGO_NOTARY_ISSUER`, o arquivo `.p8`, o ID e o emissor de uma chave de API do App Store Connect, assumem o lugar do perfil. O hardened runtime nega o microfone, a câmera, os calendários e a localização a menos que o aplicativo os reivindique, o que `build` faz quando `apple.info` possui `NSMicrophoneUsageDescription`, `NSCameraUsageDescription`, uma descrição de uso de calendários ou lembretes ou uma descrição de uso de localização.
