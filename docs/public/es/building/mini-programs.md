---
title: Miniprogramas y minijuegos
description: Compila apps de Go como miniprogramas y minijuegos de WeChat, QQ, Alipay y Douyin, previsualízalos, súbelos y usa las API de sus anfitriones.
group: Compilación y publicación
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

Cada destino escribe un proyecto para la herramienta de desarrollo de su plataforma, también en `dist/releases/miniprogram/<platform>`, que `-run` y `dev` abren; `dev` vuelve a compilar al guardar y la herramienta recarga:

| Destino | Plataforma | Herramienta |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), con su puerto de servicio activado (Ajustes, Seguridad) |
| `miniprogram_qq` | QQ | [Herramienta de desarrollo de QQ](https://q.qq.com/wiki/tools/devtool/), en macOS |
| `miniprogram_alipay` | Alipay | [Mini Program Studio de Alipay](https://opendocs.alipay.com/mini/ide/download), en macOS |
| `miniprogram_douyin` | Douyin y otras aplicaciones de ByteDance | [Herramienta de desarrollo de Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), en macOS |

`miniprogram.appid` proporciona el AppID del miniprograma en cada plataforma (`wechat`, `qq`, `alipay`, `douyin`); sin él, WeChat DevTools lo previsualiza con su AppID de visitante y las demás herramientas solicitan uno. En WeChat, `-run` y cada recompilación de `dev` cierran y vuelven a abrir automáticamente el proyecto mediante la CLI, de modo que DevTools compile los archivos nuevos. Esto se comprobó con DevTools 2.01.2510290. La barra de navegación de la plataforma muestra el título de la aplicación; con `custom_navigation`, la aplicación ocupa toda la página y su área segura la mantiene apartada del botón de menú. La aplicación lee el sistema operativo del teléfono con `Env.Simulated` verdadero, igual que en la web con `--nsgo-os`: las páginas de una pila muestran su propio `Header`, ya que ningún encabezado del sistema lo sustituye. QQ, Alipay y Douyin aún no se han probado en sus herramientas, y Alipay todavía no pasa la acción atrás a la aplicación, los fotogramas clave ni la altura del teclado.

Los miniprogramas son experimentales. Un miniprograma ejecuta únicamente aplicaciones en Go, y las plataformas limitan el módulo comprimido de la aplicación a 2 MB: una aplicación de unas pocas pantallas sobre `base` cabe, como hace `examples/gallery-miniprogram`, mientras que una con los controles de `ui` aún no, y `build` avisa cuando no cabe. Los shaders no dibujan nada allí, y las vistas web, los vídeos, los componentes nativos y los archivos de fuentes de la aplicación todavía no se muestran.
