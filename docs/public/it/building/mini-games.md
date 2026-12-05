---
title: Minigiochi
description: Esegui giochi Go come minigiochi di WeChat e Douyin.
group: Compilazione e rilascio
order: 90
---

Sperimentale. Un minigioco non ha pagine: Go dipinge l'intera app su un canvas, cosa adatta ai giochi in tempo reale. Nessuno strumento delle piattaforme ne ha ancora eseguito uno.

## Eseguire

```sh
nsgo dev -target minigame_wechat
```

Usa `minigame_douyin` per Douyin, o `minigame` per compilarli entrambi. Apre il gioco nello strumento di sviluppo della piattaforma. Caricalo come [un miniprogramma](mini-programs.md#anteprima-e-caricamento).

## Configurare

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # o portrait, il valore predefinito
  subpackages:                # risorse fuori dal pacchetto principale da 4 MB
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

Un minigioco ha il proprio AppID, non quello del suo miniprogramma. Lo strumento di WeChat non apre un gioco senza; nel frattempo va bene un AppID di test della [sandbox](https://developers.weixin.qq.com/sandbox).

## Cosa funziona

- Tocchi, pressioni prolungate e scorrimento con inerzia e rimbalzo
- Canvas, immagini, campi di testo con la tastiera della piattaforma, audio, font, feedback aptico, appunti e link
- `net/http`, `fetch` e `WebSocket`

Non ancora: transizioni, che cambiano all'istante; maschere e filtri; il pulsante indietro; cambi di tema; `core.Download`; e `Scope.Secrets` su Douyin.

## Evitare la capsula

I pulsanti menu e chiudi dell'host coprono l'angolo in alto a destra e ne ricevono i tocchi. Tieni i tuoi pulsanti fuori da `miniprogram.MenuButton(cx)`, la loro cornice.

## Dimensione

Il pacchetto principale contiene al massimo 4 MB, e l'intero gioco 30 MB su WeChat o 20 MB su Douyin. `build` dice cosa è troppo grande.

Sposta le risorse grandi in `subpackages`, per file, cartella o pattern sotto `resources/`. Un sottopacchetto si carica la prima volta che il gioco legge uno dei suoi file, o prima di iniziare con `preload: true`.

## Shader

Un gioco che compila shader o usa `gpu` disegna con WebGL 2. Gli altri disegnano in 2D e pesano circa 0,5 MB in meno. Imposta `webgl: false` o `true` per scegliere tu.

- WeChat su iOS ha WebGL 2 solo in modalità alte prestazioni: attivala per il gioco nella console MP, imposta `ios_high_performance: true` e testa su un iPhone.
- Dove WebGL 2 fallisce, gli shader non disegnano nulla e `Env.SupportsGPU()` è false.

## Rete

`net/http`, `fetch` e `WebSocket` funzionano senza modifiche. Aggiungi i tuoi domini `https` e `wss` all'elenco consentito del gioco nella console MP. WeChat non invia `PATCH` e tiene aperti al massimo 5 socket.

## Classifica degli amici

Imposta `minigame.friend_ranking: true`. Salva il punteggio di ogni giocatore con `SetCloudStorage` e disegna quelli dei suoi amici in un'immagine con `ShowRanking`:

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

È disattivata per impostazione predefinita, perché impedisce al gioco di leggere i propri canvas. Douyin usa `ttgame` invece di `wxgame`. Le altre API host, come annunci e pagamenti, sono in [Miniprogrammi](mini-programs.md#api-host-di-miniprogrammi-e-minigiochi).
