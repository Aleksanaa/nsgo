---
title: Miniprogrammi
description: Esegui app Go come miniprogrammi di WeChat, QQ, Alipay e Douyin, e caricale.
group: Compilazione e rilascio
order: 89
---

Sperimentale. Un'app Go, non un'app TSX, gira come miniprogramma. Per i giochi in tempo reale, compila un [minigioco](mini-games.md).

## Eseguire

```sh
nsgo dev -target miniprogram_wechat
```

Apre l'app nello strumento di sviluppo della piattaforma e la ricompila al salvataggio.

| Target | Strumento di sviluppo |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), con la porta di servizio attiva (Impostazioni → Sicurezza) |
| `miniprogram_qq` | [Strumento di QQ](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Strumento di Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

Indica l'AppID di ogni piattaforma in `nsgo.yaml`. Senza, WeChat mostra l'anteprima con un AppID ospite.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # risorse tenute fuori dal pacchetto principale da 2 MB
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## Limiti

- **2 MB per pacchetto.** Il pacchetto principale e ciascun sottopacchetto devono stare in 2 MB. Quando un modulo supera i 2 MB compresso, `nsgo build` lo divide automaticamente dopo il linking in sottopacchetti (`nsgo-app`, `nsgo-app-1`, … e blob `nsgo-data-0` opzionali), a meno che in `nsgo.yaml` non sia impostato `wasm.split: off`. Usa `wasm.mode` (`shared` predefinito, `memregs` quando un host non può importare globali WebAssembly mutabili tra istanze, oppure `data` per mantenere un unico `.wasm` con sottopacchetti di dati esternalizzati) e `core.Deferred` / `wasm.chunks` per rimandare le schermate pesanti in sottopacchetti caricati su richiesta (opzionalmente collocati insieme a `miniprogram.subpackages` tramite `subpackage:`). Sposta le risorse grandi in `miniprogram.subpackages` per file, cartella o pattern `path.Match` sotto `resources/`: un sottopacchetto viene caricato la prima volta che l'app legge uno dei suoi file (`Scope.ReadAsset`, immagini, video o font inclusi), oppure prima dell'avvio dell'app con `preload: true`.
- **Non disponibili**: viste web, componenti nativi personalizzati, shader e `gpu`.
- **Canvas**: QQ, Alipay e Douyin inviano un canvas come immagine a ogni modifica, quindi l'animazione scatta. WeChat disegna i canvas animati dal vivo.
- **Testato solo su WeChat.** Su Alipay, tornare indietro, i keyframe e l'altezza della tastiera non funzionano ancora.

## Buono a sapersi

- La barra di navigazione della piattaforma mostra il titolo dell'app. `miniprogram.custom_navigation: true` lascia all'app l'intera pagina.
- Alipay e le versioni vecchie di Douyin non hanno una sorgente casuale sicura, quindi lì `Env.HasSecureRandom()` è false. Genera chiavi e token sul tuo server.
- Per `Speak` su WeChat, abilita il plugin WechatSI (`wx069ba97219f66d99`) nella console MP e imposta `miniprogram.wechat_speech_plugin: "0.3.5"`.

## Anteprima e caricamento

Solo WeChat e Douyin, per miniprogrammi e [minigiochi](mini-games.md). Compila prima:

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

Installa lo strumento della piattaforma e accedi una volta:

| Piattaforma | Installare | Accedere |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | Imposta `NSGO_MINIPROGRAM_UPLOAD_KEY` con la chiave di caricamento del codice (console MP → Impostazioni di sviluppo) |
| WeChat, senza chiave | — | Accedi a WeChat DevTools |
| Miniprogrammi Douyin | `npm i -g tt-ide-cli` | `tma login` |
| Minigiochi Douyin | `npm i -g tt-minigame-ide-cli` | `tmg login` |

L'AppID viene da `nsgo.yaml`; `NSGO_MINIPROGRAM_APP_ID` lo sostituisce. Se WeChat rifiuta l'IP di questa macchina, l'errore indica l'indirizzo da aggiungere all'elenco consentito della chiave.

## API host di miniprogrammi e minigiochi

Il package `miniprogram` raggiunge ciò che WeChat e Douyin offrono per condivisione, annunci, pagamenti, messaggi in abbonamento, classifica degli amici e pulsante del club di gioco. Altrove, le sue chiamate restituiscono `miniprogram.ErrUnsupported`.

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

| API | Minigioco WeChat | Miniprogramma WeChat | Minigioco Douyin | Miniprogramma Douyin |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **Condivisione**: il menu di condivisione condivide la scheda che restituisce `OnShareRequest`, e la scheda apre l'app con la sua `Query`, che leggono `LaunchOptions` e `OnShow`.
- **Pagamenti**: il server dell'app firma i campi di `RequestPayment`. Conferma ogni ordine sul server prima di consegnarlo.
- **Classifica degli amici**: vedi i [minigiochi](mini-games.md#classifica-degli-amici).
- **Verificare la piattaforma**: `miniprogram.Current()` dice se l'app gira come miniprogramma o minigioco, e su quale piattaforma. Usalo per nascondere ciò che la revisione rifiuta, come i link fuori dall'app.
