---
title: Compilazione
description: Compilare i pacchetti di rilascio di un’app per ogni destinazione e trovare cosa distribuire.
group: Compilazione e rilascio
order: 30
---

```sh
go tool nsgo build
```

`build` scrive un pacchetto di rilascio stripped per ciascun target elencato da `nsgo.yaml` in `dist/<name>-<version>-<target>`: un `.app`, un `.ipa`, un `.apk`, le directory per Windows e Linux oppure un sito web. `-target` sostituisce l'elenco, e `all` indica ogni target che richiede soltanto Go e Xcode; aggiungi `android_x64` quando è installato un NDK Android, e `miniprogram`, oppure singolarmente `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay` o `miniprogram_douyin`, per i [mini program](../extensions.md), `minigame`, oppure singolarmente `minigame_wechat` o `minigame_douyin`, per i [mini-giochi](../extensions.md), e `harmonyos` per [HarmonyOS](../extensions.md), tutti sperimentali. `-run` avvia il pacchetto compilato per questa macchina oppure lo installa sull'iPhone, sul simulatore o sul dispositivo Android scelto da `-device`.

Tutto ciò che va distribuito finisce in `dist/releases`, l'unica directory in cui guardare:

| In `dist/releases` | Contenuto |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Installer](installers.md) per macOS, Windows e Linux |
| `*.AppImage.zsync` | Controlli per aggiornamenti delta per AppImageUpdate e launcher compatibili |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | I pacchetti iOS, tvOS e Android, per gli store o i dispositivi |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` e `flatpak/` | I [pacchetti per gli store](stores.md) di una build `store` |
| `install.sh`, `install.ps1` | Script che installano l'app dalle [release di GitHub](publishing.md#pubblicare-su-github) |
| `appcast-<target>.xml` | I feed di [aggiornamento](publishing.md#aggiornamenti) letti dalle app |
| `homebrew/<name>.rb`, `winget/` | [Cask Homebrew e manifest winget](publishing.md#canali) per il rilascio diretto |
| `*-web.zip` | Il sito, da scompattare e servire così com'è |
| `miniprogram/<platform>/` | Il progetto di ciascun mini program, da caricare dal rispettivo strumento di sviluppo |

Ogni file è chiamato `<name>-<version>-<system>-<arch>`, ad esempio `hello-1.2.0-windows-x64-setup.exe`, così gli utenti trovano quello del proprio sistema in una pagina di rilascio, e ha accanto il proprio `.sha256`. Una build di un'altra versione svuota prima la directory; le build della stessa versione, anche su altre macchine, vi si aggiungono. I pacchetti dei simulatori e di watchOS restano nelle rispettive directory `dist/<name>-<version>-<target>`.

Il sito web include `.wasm.br` e `.wasm.gz` quando sono più piccoli del modulo originale. Abilita i file precompressi sugli host che li supportano. Servili all'URL originale `.wasm` con `Content-Type: application/wasm`, il corrispondente `Content-Encoding` e `Vary: Accept-Encoding`. Il modulo originale funziona su qualsiasi host statico. [Pubblicare sul web](../web.md) tratta intestazioni semantiche, link del browser, metadati per pagina e caricamento da CDN.

## Terminale

Esegui l'app in un terminale interattivo con `go tool nsgo dev -target tui`. `go tool nsgo test -target tui` esegue lì i suoi test tramite `nsgotest.Main`, una singola applicazione per processo di test. Il terminale controlla la dimensione: una cella rappresenta 8 × 16 punti di layout. Scegli esplicitamente gli stili della tua applicazione; i componenti mantengono le loro forme e dimensioni ordinarie. `examples/tui` mostra campi, pulsanti, scorciatoie e ridimensionamento.

Compila un eseguibile da console con `go tool nsgo build -target tui_macos_arm64`, oppure con i corrispondenti `tui_macos_x64`, `tui_windows_arm64`, `tui_windows_x64`, `tui_linux_arm64` o `tui_linux_x64`. Il gruppo di compilazione/verifica `tui` li include tutti e sei, e li include anche `all`. Ogni directory del pacchetto contiene l'eseguibile e le risorse; non dispone di un installer grafico. Tutti e sei si compilano con il solo Go, tranne che una build da terminale per macOS che collega un pacchetto con librerie macOS dichiarate le firma ad hoc su un Mac; altrove le include così come pubblicate e richiede che una libreria arm64 sia già firmata.

Il backend supporta testo nelle celle, sfondi, bordi continui, ritaglio, scorrimento, focus e modifica del testo. Usa il font e i colori del terminale; Control funge da `mod`, anche su Mac. Ctrl+C copia all'interno di un editor ed esce quando nessuna associazione o editor lo intercetta. Il bracketed paste inserisce il testo senza eseguire scorciatoie e gli appunti sono locali al processo. Canvas, immagini, contenuti multimediali, componenti nativi ospitati, menu/avvisi di sistema, animazioni, zoom, modellazione bidirezionale, ellissi iniziale/centrale e un bridge verso gli appunti di sistema non sono ancora implementati. `base/terminal` rimane il controllo terminale incorporato in un'applicazione grafica.

Mentre `nsgo dev` controlla il terminale, la diagnostica dello strumento e dell'applicazione viene scritta in `.nsgo/tui.log`. All'uscita vengono ripristinati schermo, cursore e modalità del terminale prima di tornare alla shell. Gli screenshot dei test su terminale rasterizzano le celle con un font portabile fisso anziché catturare l'emulatore; usa asserzioni sul testo per i glifi Unicode assenti da quel carattere.

## Note sulle licenze

`nsgo build` inserisce `THIRD_PARTY_NOTICES.txt` nelle risorse del pacchetto autonomo. Include i testi delle licenze dei moduli Go usati da quel target, del runtime Go e del runtime Java o JavaScript incluso in NSGo. Le build web denominano il file in base al suo contenuto, come per le altre risorse. Usa `core.ThirdPartyNotices()` per mostrare lo stesso testo in una schermata dei crediti in-app. La funzione restituisce una stringa vuota in sviluppo, nei test e nelle build di librerie incorporate. Le [dichiarazioni delle librerie native](../native-libraries.md) aggiungono i rispettivi testi di licenza originali alle stesse note.

Per impostazione predefinita, una licenza di terze parti sconosciuta o mancante fa fallire la build e una licenza copyleft rilevata emette un avviso. I moduli elencati nel workspace Go dell'app (`go.work`) sono trattati come codice proprietario di prima parte insieme al modulo dell'app stessa: eventuali file di licenza che contengono vengono inclusi e non attivano i controlli sulle terze parti. Imposta ciascuna regola su `error` o `warn`. L'elenco `allow` esenta percorsi esatti di moduli da entrambe le regole e conserva eventuali testi di licenza trovati dalla build.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Incorporare in un'altra app

`-embed` impacchetta l'app per una tua app iOS o Android: un XCFramework, composto da framework dinamici con `-dynamic`, oppure un AAR la cui `NSGoView` o `NsgoView` la mostra. I programmi desktop Go mostrano le app con `nsgo.NewView` e le pagine web con il file `nsgo.js` del sito, il cui host è quello della pagina o quello indicato da `web.host` in `nsgo.yaml`. Gli esempi `examples/embed-*` del repository mostrano ciascun caso; [Incorporamento](../embedding.md) tratta il lato host.
