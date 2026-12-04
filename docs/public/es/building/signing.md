---
title: Firma y notarización
description: Firma paquetes para cada plataforma, firma las descargas de Windows con Authenticode y notariza las apps de Mac.
group: Compilación y publicación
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

Las contraseñas del almacén de claves provienen de `NSGO_KEYSTORE_PASSWORD` y `NSGO_KEY_PASSWORD`. `-team` firma el paquete de iPhone. `-profile`, `-widgets-profile`, `-share-profile`, `-clip-profile` y `-macos-profile` reemplazan desde la línea de comandos los perfiles de aprovisionamiento de la aplicación, la extensión de widgets, la extensión de compartir, el App Clip y el Mac App Store. `-installer` reemplaza la identidad de Mac Installer Distribution.

## Firmar paquetes de Windows

Authenticode identifica al editor de una descarga de Windows; [SmartScreen comprueba su reputación por separado](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation). `sign.certificate`, un `.pfx`, firma el ejecutable, el complemento de comandos, los programas y bibliotecas que aportan los recursos de la aplicación, el instalador con su desinstalador y el MSIX compilado para el canal Store; su contraseña proviene de `NSGO_CERTIFICATE_PASSWORD`. Las firmas se generan en Go, igual que las genera `signtool`, por lo que un Mac las firma sin el SDK de Windows:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

`sign.timestamp_url` usa por defecto el de DigiCert, y `none` deja las firmas sin marca de tiempo, con lo que caducan al expirar el certificado. Un certificado en un token de hardware o en un servicio en la nube firma en su lugar mediante un comando propio, en el que `%1` es el archivo a firmar y que la compilación ejecuta para cada archivo anterior:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

`build` se detiene si el comando tiene éxito pero deja el ejecutable de la aplicación, el complemento de comandos, un recurso PE o el ejecutable de instalación sin una firma Authenticode incrustada.

El desinstalador incluido en el instalador se firma antes de incrustarse, con el mismo `sign.certificate` o `sign.sign_command` que la aplicación y el instalador. `-certificate`, `-sign-command` y `-timestamp-url` configuran estos valores desde la línea de comandos.

## Notarizar

Las aplicaciones descargadas en un Mac se abren sin la advertencia de Gatekeeper una vez que Apple las ha notarizado. Firma con un Developer ID y especifica las credenciales que `notarytool` guarda en tu llavero:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` firma entonces con el entorno de ejecución reforzado, envía la imagen de disco, espera el veredicto de Apple (unos minutos) y grapa el tique a la imagen y a la aplicación; un rechazo imprime el registro de Apple. En CI, `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` y `NSGO_NOTARY_ISSUER`, el archivo `.p8`, el ID y el emisor de una clave de API de App Store Connect, ocupan el lugar del perfil. El entorno de ejecución reforzado deniega el micrófono, la cámara, los calendarios y la ubicación salvo que la aplicación los solicite, lo cual hace `build` cuando `apple.info` contiene `NSMicrophoneUsageDescription`, `NSCameraUsageDescription`, una descripción de uso de calendarios o recordatorios, o una descripción de uso de ubicación.
