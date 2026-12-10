---
title: Miniprogramme
description: Go-Apps als Miniprogramme von WeChat, QQ, Alipay und Douyin ausführen und hochladen.
group: Erstellen und veröffentlichen
order: 89
---

Experimentell. Eine Go-App, keine TSX-App, läuft als Miniprogramm. Für Echtzeitspiele baue ein [Minispiel](mini-games.md).

## Ausführen

```sh
nsgo dev -target miniprogram_wechat
```

Das öffnet die App im Entwicklertool der Plattform und baut sie beim Speichern neu.

| Ziel | Entwicklertool |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), mit eingeschaltetem Service-Port (Einstellungen → Sicherheit) |
| `miniprogram_qq` | [Tool von QQ](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Tool von Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

Gib die AppID jeder Plattform in `nsgo.yaml` an. Ohne sie zeigt WeChat die Vorschau mit einer Gast-AppID.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # Ressourcen außerhalb des 2-MB-Hauptpakets
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## Grenzen

- **2 MB pro Paket.** Das Hauptpaket und jedes Unterpaket müssen jeweils in 2 MB passen. Übersteigt ein Modul komprimiert 2 MB, teilt `nsgo build` es nach dem Linken automatisch auf Unterpakete auf (`nsgo-app`, `nsgo-app-1`, … sowie optionale `nsgo-data-0`-Blobs), sofern `wasm.split: off` nicht in `nsgo.yaml` gesetzt ist. Nutze `wasm.mode` (standardmäßig `shared`, `memregs` wenn ein Host keine veränderlichen WebAssembly-Globals zwischen Instanzen importieren kann, oder `data` für eine einzelne `.wasm`-Datei mit ausgelagerten Daten-Unterpaketen) und `core.Deferred` / `wasm.chunks`, um schwere Bildschirme in bei Bedarf geladene Unterpakete auszulagern (optional über `subpackage:` gemeinsam mit `miniprogram.subpackages`). Verschiebe große Ressourcen per Datei, Ordner oder `path.Match`-Muster unter `resources/` in `miniprogram.subpackages`: Ein Unterpaket lädt, sobald die App erstmals eine seiner Dateien liest (`Scope.ReadAsset`, Bilder, Videos oder gebündelte Schriftarten), oder mit `preload: true` schon vor dem App-Start.
- **Nicht verfügbar**: Webansichten, eigene native Komponenten, Shader und `gpu`.
- **Leinwände**: QQ, Alipay und Douyin senden eine Leinwand bei jeder Änderung als Bild, sodass Animation ruckelt. WeChat zeichnet animierte Leinwände live.
- **Nur auf WeChat getestet.** Auf Alipay funktionieren Zurückgehen, Keyframes und die Höhe der Tastatur noch nicht.

## Gut zu wissen

- Die Navigationsleiste der Plattform zeigt den Titel der App. `miniprogram.custom_navigation: true` lässt die App die Seite füllen.
- Alipay und ältere Douyin-Versionen haben keine sichere Zufallsquelle, also ist `Env.HasSecureRandom()` dort false. Erzeuge Schlüssel und Tokens auf deinem Server.
- Für `Speak` auf WeChat aktiviere das Plugin WechatSI (`wx069ba97219f66d99`) in der MP-Konsole und setze `miniprogram.wechat_speech_plugin: "0.3.5"`.

## Vorschau und Hochladen

Nur WeChat und Douyin, für Miniprogramme und [Minispiele](mini-games.md). Baue zuerst:

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

Installiere das Tool der Plattform und melde dich einmal an:

| Plattform | Installieren | Anmelden |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | Setze `NSGO_MINIPROGRAM_UPLOAD_KEY` auf den Code-Upload-Schlüssel (MP-Konsole → Entwicklungseinstellungen) |
| WeChat, ohne Schlüssel | — | Melde dich in WeChat DevTools an |
| Douyin-Miniprogramme | `npm i -g tt-ide-cli` | `tma login` |
| Douyin-Minispiele | `npm i -g tt-minigame-ide-cli` | `tmg login` |

Die AppID kommt aus `nsgo.yaml`; `NSGO_MINIPROGRAM_APP_ID` überschreibt sie. Lehnt WeChat die IP dieses Rechners ab, nennt der Fehler die Adresse, die auf die Positivliste des Schlüssels muss.

## Host-APIs für Miniprogramme und Minispiele

Das Paket `miniprogram` erreicht, was WeChat und Douyin für Teilen, Werbung, Zahlungen, Abo-Nachrichten, Freundes-Ranglisten und den Spielclub-Button bieten. Anderswo geben seine Aufrufe `miniprogram.ErrUnsupported` zurück.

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

| API | WeChat-Minispiel | WeChat-Miniprogramm | Douyin-Minispiel | Douyin-Miniprogramm |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **Teilen**: Das Teilen-Menü teilt die Karte, die `OnShareRequest` zurückgibt, und die Karte öffnet die App mit ihrer `Query`, die `LaunchOptions` und `OnShow` lesen.
- **Zahlungen**: Der Server der App signiert die Felder von `RequestPayment`. Bestätige jede Bestellung auf dem Server, bevor du lieferst.
- **Freundes-Rangliste**: siehe [Minispiele](mini-games.md#freundes-rangliste).
- **Plattform prüfen**: `miniprogram.Current()` sagt, ob die App als Miniprogramm oder Minispiel läuft, und auf welcher Plattform. Nutze es, um zu verbergen, was die Prüfung ablehnt, etwa Links aus der App heraus.
