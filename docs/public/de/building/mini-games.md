---
title: Minispiele
description: Go-Spiele als Minispiele von WeChat und Douyin ausführen.
group: Erstellen und veröffentlichen
order: 90
---

Experimentell. Ein Minispiel hat keine Seiten: Go malt die ganze App auf eine Leinwand, was zu Echtzeitspielen passt. Noch kein Plattform-Tool hat eines ausgeführt.

## Ausführen

```sh
nsgo dev -target minigame_wechat
```

Nutze `minigame_douyin` für Douyin oder `minigame`, um beide zu bauen. Das öffnet das Spiel im Entwicklertool der Plattform. Lade es wie [ein Miniprogramm](mini-programs.md#vorschau-und-hochladen) hoch.

## Einrichten

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # oder portrait, die Vorgabe
  subpackages:                # Assets außerhalb des 4-MB-Hauptpakets
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

Ein Minispiel hat seine eigene AppID, nicht die seines Miniprogramms. Das Tool von WeChat öffnet kein Spiel ohne eine; bis dahin genügt eine Test-AppID aus der [Sandbox](https://developers.weixin.qq.com/sandbox).

## Was funktioniert

- Tippen, langes Drücken und Scrollen mit Schwung und Federn
- Leinwände, Bilder, Textfelder mit der Tastatur der Plattform, Ton, Schriften, Haptik, Zwischenablage und Links
- `net/http`, `fetch` und `WebSocket`

Noch nicht: Übergänge, die sofort umschalten; Masken und Filter; der Zurück-Button; Theme-Wechsel; `core.Download`; und `Scope.Secrets` auf Douyin.

## Die Kapsel meiden

Die Menü- und Schließen-Buttons des Hosts verdecken die obere rechte Ecke und nehmen ihre Berührungen. Halte deine Buttons aus `miniprogram.MenuButton(cx)` heraus, ihrem Rahmen.

## Größe

Das Hauptpaket fasst höchstens 4 MB und das ganze Spiel 30 MB auf WeChat oder 20 MB auf Douyin. `build` sagt, was zu groß ist.

Verschiebe große Assets in `subpackages`, nach Datei, Ordner oder Muster unter `resources/`. Ein Unterpaket lädt, wenn das Spiel zum ersten Mal eine seiner Dateien liest, oder mit `preload: true` vor dem Start.

## Shader

Ein Spiel, das Shader kompiliert oder `gpu` nutzt, zeichnet mit WebGL 2. Andere zeichnen in 2D und sind etwa 0,5 MB kleiner. Setze `webgl: false` oder `true`, um selbst zu wählen.

- WeChat auf iOS hat WebGL 2 nur im Hochleistungsmodus: Schalte ihn für das Spiel in der MP-Konsole ein, setze `ios_high_performance: true` und teste auf einem iPhone.
- Wo WebGL 2 scheitert, zeichnen Shader nichts, und `Env.SupportsGPU()` ist false.

## Netzwerk

`net/http`, `fetch` und `WebSocket` funktionieren unverändert. Füge deine `https`- und `wss`-Domains in der MP-Konsole der Positivliste des Spiels hinzu. WeChat sendet kein `PATCH` und hält höchstens 5 Sockets offen.

## Freundes-Rangliste

Setze `minigame.friend_ranking: true`. Speichere den Punktestand jedes Spielers mit `SetCloudStorage` und zeichne die seiner Freunde mit `ShowRanking` in ein Bild:

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

Sie ist standardmäßig aus, da sie das Spiel daran hindert, seine eigenen Leinwände zu lesen. Douyin nutzt `ttgame` statt `wxgame`. Die anderen Host-APIs, etwa Werbung und Zahlungen, stehen unter [Miniprogramme](mini-programs.md#host-apis-für-miniprogramme-und-minispiele).
