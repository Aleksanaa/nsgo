---
title: Miniprogramas
description: Ejecuta apps Go como miniprogramas de WeChat, QQ, Alipay y Douyin, y súbelas.
group: Compilación y publicación
order: 89
---

Experimental. Una app Go, no una TSX, se ejecuta como miniprograma. Para juegos en tiempo real, compila un [minijuego](mini-games.md).

## Ejecutar

```sh
nsgo dev -target miniprogram_wechat
```

Esto abre la app en la herramienta de desarrollo de la plataforma y la recompila al guardar.

| Objetivo | Herramienta de desarrollo |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), con el puerto de servicio activado (Ajustes → Seguridad) |
| `miniprogram_qq` | [Herramienta de QQ](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Herramienta de Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

Indica el AppID de cada plataforma en `nsgo.yaml`. Sin él, WeChat previsualiza con un AppID de invitado.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # recursos fuera del paquete principal de 2 MB
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## Límites

- **2 MB por paquete.** El paquete principal y cada subpaquete deben caber en 2 MB cada uno. Cuando un módulo supera los 2 MB comprimido, `nsgo build` lo divide automáticamente tras el enlazado en varios subpaquetes (`nsgo-app`, `nsgo-app-1`, … y blobs opcionales `nsgo-data-0`), salvo que `wasm.split: off` esté configurado en `nsgo.yaml`. Usa `wasm.mode` (`shared` por defecto, `memregs` cuando el anfitrión no puede importar globales mutables de WebAssembly entre instancias, o `data` para mantener un único `.wasm` con subpaquetes de datos externos) y `core.Deferred` / `wasm.chunks` para diferir pantallas pesadas a subpaquetes bajo demanda (opcionalmente junto con `miniprogram.subpackages` mediante `subpackage:`). Mueve recursos grandes a `miniprogram.subpackages` por archivo, carpeta o patrón `path.Match` bajo `resources/`: un subpaquete se carga la primera vez que la app lee uno de sus archivos (`Scope.ReadAsset`, imágenes, vídeos o fuentes incluidas), o antes de iniciar la app con `preload: true`.
- **No disponible**: vistas web, componentes nativos propios, shaders y `gpu`.
- **Lienzos**: QQ, Alipay y Douyin envían un lienzo como imagen cada vez que cambia, así que la animación da tirones. WeChat dibuja los lienzos animados en directo.
- **Probado solo en WeChat.** En Alipay, volver atrás, los fotogramas clave y la altura del teclado aún no funcionan.

## Conviene saber

- La barra de navegación de la plataforma muestra el título de la app. `miniprogram.custom_navigation: true` deja que la app ocupe la página.
- Alipay y las versiones antiguas de Douyin no tienen fuente aleatoria segura, así que `Env.HasSecureRandom()` es false allí. Genera claves y tokens en tu servidor.
- Para `Speak` en WeChat, activa el plugin WechatSI (`wx069ba97219f66d99`) en la consola MP y pon `miniprogram.wechat_speech_plugin: "0.3.5"`.

## Vista previa y subida

Solo WeChat y Douyin, para miniprogramas y [minijuegos](mini-games.md). Compila primero:

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

Instala la herramienta de la plataforma e inicia sesión una vez:

| Plataforma | Instalar | Iniciar sesión |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | Pon en `NSGO_MINIPROGRAM_UPLOAD_KEY` la clave de subida de código (consola MP → Ajustes de desarrollo) |
| WeChat, sin clave | — | Inicia sesión en WeChat DevTools |
| Miniprogramas de Douyin | `npm i -g tt-ide-cli` | `tma login` |
| Minijuegos de Douyin | `npm i -g tt-minigame-ide-cli` | `tmg login` |

El AppID viene de `nsgo.yaml`; `NSGO_MINIPROGRAM_APP_ID` lo sustituye. Si WeChat rechaza la IP de esta máquina, el error indica la dirección que hay que añadir a la lista permitida de la clave.

## API del anfitrión de miniprogramas y minijuegos

El paquete `miniprogram` llega a lo que ofrecen WeChat y Douyin para compartir, anuncios, pagos, mensajes de suscripción, clasificación de amigos y botón del club de juego. En otros sitios, sus llamadas devuelven `miniprogram.ErrUnsupported`.

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "Beat level " + level.Get(), Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| API | Minijuego WeChat | Miniprograma WeChat | Minijuego Douyin | Miniprograma Douyin |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **Compartir**: el menú de compartir comparte la tarjeta que devuelve `OnShareRequest`, y la tarjeta abre la app con su `Query`, que leen `LaunchOptions` y `OnShow`.
- **Pagos**: el servidor de la app firma los campos de `RequestPayment`. Confirma cada pedido en el servidor antes de entregarlo.
- **Clasificación de amigos**: consulta [minijuegos](mini-games.md#clasificación-de-amigos).
- **Comprobar la plataforma**: `miniprogram.Current()` dice si la app se ejecuta como miniprograma o minijuego, y en qué plataforma. Úsalo para ocultar lo que la revisión rechaza, como enlaces fuera de la app.
