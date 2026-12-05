---
title: Firma y notarización
description: Firma los paquetes de cada plataforma, firma las descargas de Windows y notariza las apps de Mac.
group: Compilación y publicación
order: 84
---

## Firmar

Indica tus archivos de firma en `nsgo.yaml`:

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

- Las contraseñas vienen del entorno: `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD` y `NSGO_CERTIFICATE_PASSWORD`.
- `-team` firma una compilación para iPhone; `-profile`, `-macos-profile` y las demás opciones `-…-profile` sustituyen los perfiles.
- Una app de Apple Watch se compila como IPA solo para el reloj; da a la app del reloj su propio perfil con `sign.watch_profile`, o usa un perfil comodín.

## Firmar paquetes de Windows

`sign.certificate`, un `.pfx`, firma el ejecutable, sus bibliotecas, el instalador y el MSIX. La firma se hace en Go, así que un Mac firma compilaciones de Windows sin el SDK de Windows:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

Un certificado en un token de hardware o un servicio en la nube firma mediante tu propio comando, donde `%1` es el archivo:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

La firma prueba el editor; la [reputación de SmartScreen](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) se gana por separado.

## Notarizar

Las apps de Mac notarizadas se abren sin el aviso de Gatekeeper. Guarda tus credenciales una vez:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

Después firma con un Developer ID e indícalas:

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` firma con el runtime reforzado, envía la imagen de disco, espera unos minutos y grapa el ticket. En CI, define `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` y `NSGO_NOTARY_ISSUER` a partir de una clave de API de App Store Connect. Las descripciones de uso de `apple.info`, como la del micrófono, añaden los entitlements que necesita el runtime reforzado.
