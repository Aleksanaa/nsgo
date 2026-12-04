---
title: HarmonyOS
description: Compila una vista previa de HarmonyOS de una app de Go y firma su HAP.
group: Compilación y publicación
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos` escribe `<name>-<version>-harmonyos.hap` en `dist/releases`. El motor se ejecuta como WebAssembly en ArkWeb, y un anfitrión ArkTS dibuja lo que monta con vistas ArkUI, de modo que el texto, los campos, el desplazamiento y los cuadros de diálogo son los del propio sistema. Con `hdc` en `PATH`, `-run` instala el HAP en el dispositivo o emulador conectado y lo inicia, y `nsgo test -target harmonyos` ejecuta las pruebas de una aplicación desde un HAP sin firmar en un emulador bajo una identidad de paquete `.nsgotest` separada, eliminando ese HAP de prueba tras la ejecución para que la aplicación instalada siga disponible.

Para compilar el anfitrión ArkTS a partir de las plantillas y usar el `id` de la aplicación como nombre del paquete, pon `hvigorw` en `PATH` y configura `OHOS_BASE_SDK_HOME` apuntando a un SDK de OpenHarmony con API 26 (`26.0.0`), la versión de SDK de compilación y destino de las plantillas. `build.harmonyos_bundles` elige `auto` (el predeterminado), `exact` (que requiere el SDK) o `padded` (que rellena el ID hasta la longitud fija del anfitrión enviado en el repositorio y no necesita SDK). Las pruebas de destino usan la misma configuración e imprimen qué anfitrión empaquetaron. `harmonyos.permissions` enumera los nombres `ohos.permission` que solicita la aplicación, como `MICROPHONE` y `CAMERA`, y `widget.title` es lo que muestra su tarjeta en la pantalla de inicio.

HarmonyOS es una vista previa. Los emuladores pueden instalar HAP sin firmar. [Las notas de arquitectura](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) enumeran las funciones de ArkUI que dibuja la vista previa.

## HAPs firmados

Establece `harmonyos.signing` para firmar un HAP con tus materiales de AppGallery Connect. Una instalación directa en un teléfono Huawei necesita un certificado y un perfil de depuración para ese dispositivo. Usa los materiales de lanzamiento para la distribución. [Guía de firma de Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Las rutas son relativas a `nsgo.yaml`. Establece `NSGO_HARMONY_KEYSTORE_PASSWORD` y `NSGO_HARMONY_KEY_PASSWORD` en el entorno. La firma utiliza `hap-sign-tool.jar` del SDK y Java de `JAVA_HOME` o `PATH`. La compilación mantiene el `id` exacto de la aplicación para coincidir con el perfil, por lo que firmar necesita el SDK y `hvigorw` incluso en modo `auto`. `go tool nsgo doctor`, ejecutado en el directorio de la aplicación, comprueba la configuración de firma y el nombre de paquete del perfil sin contraseñas. `build -run` entrega a `hdc` el HAP firmado.
