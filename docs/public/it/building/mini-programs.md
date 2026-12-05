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
```

## Limiti

- **2 MB.** L'app compressa deve stare in 2 MB. Poche schermate con `base` ci stanno, come [`examples/gallery-miniprogram`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery-miniprogram); le app che usano `ui` non ancora. `build` ti avvisa.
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
