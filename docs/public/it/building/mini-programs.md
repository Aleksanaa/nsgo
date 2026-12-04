---
title: Mini programmi e mini giochi
description: Compilare app Go come mini programmi e mini giochi di WeChat, QQ, Alipay e Douyin, vederli in anteprima, caricarli e usare le API dei loro host.
group: Compilazione e rilascio
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

Ogni target scrive un progetto per lo strumento di sviluppo della propria piattaforma, anche in `dist/releases/miniprogram/<platform>`, che `-run` e `dev` aprono; `dev` ricompila al salvataggio e lo strumento ricarica:

| Target | Piattaforma | Strumento |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), con la porta di servizio attiva (Settings, Security) |
| `miniprogram_qq` | QQ | [Strumento di sviluppo QQ](https://q.qq.com/wiki/tools/devtool/), su macOS |
| `miniprogram_alipay` | Alipay | [Mini Program Studio di Alipay](https://opendocs.alipay.com/mini/ide/download), su macOS |
| `miniprogram_douyin` | Douyin e le altre app di ByteDance | [Strumento di sviluppo Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), su macOS |

`miniprogram.appid` fornisce l'AppID del mini program su ciascuna piattaforma (`wechat`, `qq`, `alipay`, `douyin`); senza di esso, WeChat DevTools lo visualizza in anteprima con il proprio AppID turistico e gli altri strumenti ne richiedono uno. Su WeChat, `-run` e ogni ricompilazione `dev` chiudono e riaprono automaticamente il progetto tramite la CLI, così DevTools compila i file aggiornati. Questo comportamento è stato verificato con DevTools 2.01.2510290. La barra di navigazione della piattaforma mostra il titolo dell'app; con `custom_navigation`, l'app riempie la pagina e la sua area sicura la mantiene libera dal pulsante di menu. L'app legge il sistema operativo del telefono con `Env.Simulated` impostato su true, come sul web con `--nsgo-os`: le pagine di uno stack mostrano il proprio `Header`, poiché nessun header di sistema lo sostituisce. QQ, Alipay e Douyin non sono ancora stati provati nei rispettivi strumenti, e Alipay non gestisce ancora il ritorno indietro tramite l'app, i keyframe o l'altezza della tastiera.

I mini program sono sperimentali. Un mini program esegue soltanto app Go, e le piattaforme limitano a 2 MB il modulo compresso dell'app: un'app di poche schermate su `base` rientra nel limite, come fa `examples/gallery-miniprogram`, una basata sui controlli di `ui` non ancora, e `build` segnala quando non ci sta. Lì gli shader non disegnano nulla, e viste web, video, componenti nativi e file di font dell'app non sono ancora mostrati.
