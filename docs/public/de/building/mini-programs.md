---
title: Mini-Programme und Mini-Spiele
description: Go-Apps als Mini-Programme und Mini-Spiele für WeChat, QQ, Alipay und Douyin bauen, ansehen, hochladen und die APIs ihrer Hosts nutzen.
group: Erstellen und veröffentlichen
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

Jedes Ziel schreibt ein Projekt für das Entwicklerwerkzeug seiner Plattform – ebenfalls in `dist/releases/miniprogram/<platform>` –, das `-run` und `dev` öffnen; `dev` baut beim Speichern neu, und das Werkzeug lädt neu:

| Zielplattform | Plattform | Werkzeug |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), mit eingeschaltetem Service-Port (Settings, Security) |
| `miniprogram_qq` | QQ | [QQs Entwicklerwerkzeug](https://q.qq.com/wiki/tools/devtool/) unter macOS |
| `miniprogram_alipay` | Alipay | [Alipays Mini Program Studio](https://opendocs.alipay.com/mini/ide/download) unter macOS |
| `miniprogram_douyin` | Douyin und weitere Apps von ByteDance | [Douyins Entwicklerwerkzeug](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download) unter macOS |

`miniprogram.appid` gibt die AppID des Mini-Programms auf jeder Plattform an (`wechat`, `qq`, `alipay`, `douyin`); ohne eine solche öffnet WeChat DevTools die Vorschau mit seiner Tourist-AppID, und die anderen Werkzeuge fragen danach. Bei WeChat schließen und öffnen `-run` sowie jeder `dev`-Rebuild das Projekt automatisch über die CLI, sodass DevTools die frischen Dateien kompiliert. Dies wurde mit DevTools 2.01.2510290 geprüft. Die Navigationsleiste der Plattform zeigt den Titel der App; mit `custom_navigation` füllt die App die Seite, und ihre Safe Area hält sie vom Menü-Button frei. Die App liest das Betriebssystem des Telefons mit `Env.Simulated` auf `true`, wie im Web mit `--nsgo-os`: Die Seiten eines Stacks zeigen ihren eigenen `Header`, da kein System-Header ihn ersetzt. QQ, Alipay und Douyin wurden in ihren Werkzeugen noch nicht erprobt, und Alipay unterstützt bislang weder Zurück durch die App noch Keyframes oder die Tastaturhöhe.

Mini-Programme sind experimentell. Ein Mini-Programm führt ausschließlich Go-Apps aus, und die Plattformen begrenzen das komprimierte Modul der App auf 2 MB: Eine App mit wenigen Bildschirmen auf `base` passt hinein – wie `examples/gallery-miniprogram` –, eine mit Steuerelementen aus `ui` noch nicht, und `build` meldet, wenn eine App das Limit überschreitet. Shader zeichnen dort nichts, und Web-Views, Videos, native Komponenten sowie eigene Schriftdateien der App werden noch nicht dargestellt.
