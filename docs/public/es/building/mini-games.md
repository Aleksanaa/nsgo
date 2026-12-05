---
title: Minijuegos
description: Ejecuta juegos Go como minijuegos de WeChat y Douyin.
group: Compilación y publicación
order: 90
---

Experimental. Un minijuego no tiene páginas: Go pinta toda la app en un lienzo, lo que encaja con juegos en tiempo real. Ninguna herramienta de las plataformas ha ejecutado uno todavía.

## Ejecutar

```sh
nsgo dev -target minigame_wechat
```

Usa `minigame_douyin` para Douyin, o `minigame` para compilar ambos. Esto abre el juego en la herramienta de desarrollo de la plataforma. Súbelo como [un miniprograma](mini-programs.md#vista-previa-y-subida).

## Configurar

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # o portrait, el valor por defecto
  subpackages:                # recursos fuera del paquete principal de 4 MB
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

Un minijuego tiene su propio AppID, no el de su miniprograma. La herramienta de WeChat no abre un juego sin uno; mientras tanto sirve un AppID de prueba del [sandbox](https://developers.weixin.qq.com/sandbox).

## Qué funciona

- Toques, pulsaciones largas y desplazamiento con inercia y rebote
- Lienzos, imágenes, campos de texto con el teclado de la plataforma, sonido, fuentes, háptica, portapapeles y enlaces
- `net/http`, `fetch` y `WebSocket`

Aún no: transiciones, que cambian al instante; máscaras y filtros; el botón atrás; cambios de tema; `core.Download`; y `Scope.Secrets` en Douyin.

## Evita la cápsula

Los botones de menú y cierre del anfitrión cubren la esquina superior derecha y reciben sus toques. Mantén tus botones fuera de `miniprogram.MenuButton(cx)`, su marco.

## Tamaño

El paquete principal admite como mucho 4 MB, y el juego entero 30 MB en WeChat o 20 MB en Douyin. `build` indica qué es demasiado grande.

Mueve los recursos grandes a `subpackages`, por archivo, carpeta o patrón bajo `resources/`. Un subpaquete se carga la primera vez que el juego lee uno de sus archivos, o antes de empezar con `preload: true`.

## Shaders

Un juego que compila shaders o usa `gpu` dibuja con WebGL 2. Los demás dibujan en 2D y pesan unos 0,5 MB menos. Pon `webgl: false` o `true` para elegir tú.

- WeChat en iOS solo tiene WebGL 2 en modo de alto rendimiento: actívalo para el juego en la consola MP, pon `ios_high_performance: true` y prueba en un iPhone.
- Donde WebGL 2 falla, los shaders no dibujan nada y `Env.SupportsGPU()` es false.

## Red

`net/http`, `fetch` y `WebSocket` funcionan sin cambios. Añade tus dominios `https` y `wss` a la lista permitida del juego en la consola MP. WeChat no envía `PATCH` y mantiene como mucho 5 sockets abiertos.

## Clasificación de amigos

Pon `minigame.friend_ranking: true`. Guarda la puntuación de cada jugador con `SetCloudStorage` y dibuja las de sus amigos en una imagen con `ShowRanking`:

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

Está desactivada por defecto, porque impide que el juego lea sus propios lienzos. Douyin usa `ttgame` en lugar de `wxgame`. Las demás API del anfitrión, como anuncios y pagos, están en [Miniprogramas](mini-programs.md#api-del-anfitrión-de-miniprogramas-y-minijuegos).
