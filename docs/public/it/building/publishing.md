---
title: Pubblicazione e aggiornamenti
description: Pubblicare su GitHub e itch.io e lasciare che le app si aggiornino da sole tramite canali di rilascio e distribuzioni graduali.
group: Compilazione e rilascio
order: 36
---

## Pubblicare su GitHub

Quando la build include un target macOS, Windows o Linux, `dist/releases` contiene anche `install.sh` e `install.ps1`, che installano l'app dalle release del repository GitHub indicato da `release.github`, altrimenti da quello su cui punta il remote Git `origin` dell'app; senza nessuno dei due `build` non li scrive e lo segnala. Carica i relativi file — quelli al livello principale escludendo `miniprogram/` — nella release con tag `v<version>` (`release.tag_prefix` sostituisce `v`; gli script codificano i caratteri URL riservati presenti in quel prefisso):

```sh
gh release create v1.2.0 dist/releases/*.*
```

Gli utenti installano o aggiornano quindi l'app con una sola riga, stampata dalla build:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Su macOS lo script copia l'app dall'immagine disco in `/Applications`, oppure `~/Applications` quando non può scrivere lì; su Linux installa il pacchetto Arch con `pacman`, altrimenti quello Debian con `apt-get` o `dpkg`, tramite `sudo`; su Windows esegue l'installer in modalità silenziosa, che installa dove l'app è già presente. Ciascuno controlla prima il file rispetto al proprio checksum. `<NAME>_VERSION`, ovvero il nome dell'app in maiuscolo come `HELLO_VERSION=1.1.0`, installa un'altra release, e `<NAME>_DOWNLOAD_URL` scarica da un mirror.

## Pubblicare su itch.io

Imposta `itch.project` sullo slug `owner/game` del tuo gioco su itch.io in `nsgo.yaml`. Per sovrascrivere i nomi dei canali, imposta `itch.channels` per target di build. I valori predefiniti sono `html5` per il web, `osx-<arch>` per macOS, `windows-<arch>` per Windows e `linux-<arch>` per Linux.

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Con `BUTLER_API_KEY` impostata come secret in CI, compila e carica i target.

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

Usa gli stessi `-output` e `-version` su entrambi i comandi se li sovrascrivi. Il caricamento prende la directory del pacchetto di ciascun target e imposta la versione su itch.io sulla versione della build. NSGo utilizza `butler` presente su `PATH` oppure scarica una copia fissata da itch.io. Dopo il primo caricamento web, imposta il tipo di gioco su itch.io su HTML e contrassegna il caricamento come giocabile nel browser. [Documentazione di Butler](https://itch.io/docs/butler/pushing.html)

## Aggiornamenti

`updates` fa sì che l'app si mantenga aggiornata nel modo previsto dalla sua piattaforma e dal canale da cui gli utenti la ottengono:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen` stampa una coppia di chiavi e non scrive alcun file: inserisci la chiave pubblica in `updates.key` ed effettua il commit, e conserva quella segreta fuori dal repository, in un gestore di password e in `NSGO_UPDATES_KEY` dove vengono compilate le release, ad esempio un secret di GitHub Actions. Ogni build diretta firma gli installer con la chiave segreta e scrive `appcast-<target>.xml` accanto a essi, un feed nel formato di [Sparkle](https://sparkle-project.org) che l'app legge sotto `feed`: carica gli appcast insieme agli installer. Senza la chiave segreta, `build` non scrive alcun appcast per macOS o Windows, poiché questi installano solo installer firmati, mentre le app Linux e Android che leggono un appcast non firmato aprono la pagina della release anziché installarne il pacchetto.

`-release-notes notes.md` inserisce un file Markdown delle note della release, ad esempio la sua sezione del changelog, in ciascun appcast, renderizzato come HTML escludendo eventuale HTML grezzo presente nel file. Sparkle e WinSparkle lo mostrano nelle proprie finestre di aggiornamento, mentre il prompt su Linux e Android lo mostra come testo sotto la versione, fino a 1.500 caratteri; le app lo leggono come `core.UpdateCheck.Notes`.

| Target | Come si aggiorna una build diretta |
| --- | --- |
| macOS | Sparkle, che `build` inserisce nell'app, controlla quotidianamente, propone la nuova versione, scarica l'immagine disco, ne verifica la firma, la installa e riavvia l'app; il menu predefinito dell'app include Verifica aggiornamenti…, che un'app con un proprio menu aggiunge tramite `updater.Check` |
| Windows | WinSparkle, accanto all'eseguibile, fa lo stesso nella lingua mostrata dall'app all'avvio, quando WinSparkle ne dispone, ed esegue l'installer in modalità silenziosa, che avvia la nuova versione |
| Linux, Android | L'app legge il proprio appcast e, una volta che l'utente sceglie Aggiorna, scarica in streaming e verifica direttamente su disco il pacchetto firmato segnalando l'avanzamento (`updater.Status` e l'indicatore di avanzamento dell'attività della piattaforma), quindi lo installa tramite `pkexec dpkg`, `pkexec pacman` (`.pkg.tar.gz`/`.pkg.tar.zst`), sostituzione atomica dell'AppImage (con riavvio su Linux) o il programma di installazione pacchetti di Android; installazioni al di fuori di questi formati o un appcast non firmato offrono invece la pagina della release |
| iOS | L'app interroga l'App Store, che la aggiorna, e offre la propria pagina sullo store |

Per un'app web autonoma pubblicata, `updater.Check(cx)` confronta la release in esecuzione con un `nsgo.json` aggiornato e propone il ricaricamento previa conferma. Rileva inoltre i file di build modificati sotto la stessa etichetta di versione. Non richiede alcuna chiave appcast; i canali espliciti `none`/`steam` disabilitano comunque i controlli e gli host incorporati gestiscono autonomamente i propri ricaricamenti. I mini program usano il gestore degli aggiornamenti della propria piattaforma e si riavviano solo quando l'aggiornamento scaricato è pronto. Questi target controllano quando l'app richiama l'updater; la tempistica di controllo e scaricamento dei mini program spetta all'host. Non espongono setter per la preferenza di controllo automatico. Un gestore personalizzato `cx.CheckForUpdates` usa `UpdateCheck.Restart` per un aggiornamento preparato la cui etichetta di versione può mancare.

### Canali

Il canale decide chi aggiorna l'app. `-channel` sostituisce `updates.channel` per una singola build, così un solo progetto compila per ciascuno:

| Canale | Per | I pacchetti |
| --- | --- | --- |
| `direct` | GitHub, un sito web, cask Homebrew e winget, che installano i file stessi della release | Si aggiornano da soli come sopra |
| `store` | App Store, Mac App Store, Microsoft Store, Google Play, Flathub e altri store | Sono i [pacchetti per gli store](stores.md) e non contengono alcun programma di auto-aggiornamento; iOS e macOS interrogano il proprio App Store senza una chiave e un'installazione Google Play può usare il flusso di aggiornamento nativo di Play |
| `steam` | Steam | Producono [directory depot](stores.md#depot-steam) aggiornate da Steam |
| `none` | Distribuzioni Linux e chiunque reimpacchetti l'app | Non effettuano alcun controllo |

Gli store rifiutano le app che si aggiornano da sole, quindi carica una build `store`, mai una diretta. Ogni release diretta con installer macOS o Windows scrive anche un cask Homebrew (`dist/releases/homebrew/<name>.rb`, che dichiara `auto_updates true`, i checksum e gli URL di scaricamento per le immagini disco compilate e un collegamento `binary` a ciascuno dei [comandi](installers.md#comandi) dell'app) e un manifest multi-file per winget (`dist/releases/winget/<id>.yaml`, `<id>.installer.yaml` e `<id>.locale.en-US.yaml` per gli installer NSIS compilati). Ovunque il sistema indichi chi ha installato l'app, l'app controlla anche questo: un'app Android proveniente da un altro store, un Flatpak o Snap e una build TestFlight lasciano gli aggiornamenti a quello store. Un `updater.Check` manuale in un'installazione Google Play chiede a Play In-App Updates di offrire il proprio flusso immediato quando consentito; Play gestisce consenso, scaricamento, installazione e riavvio. Le build di sviluppo non entrano mai in quel flusso. I pacchetti Android autonomi includono l'SDK; gli [host di incorporamento](../embedding.md#android) lo forniscono tramite Gradle.

### Verifica dall'app

`updater.Check(cx)` verifica come fa una voce di menu *Verifica aggiornamenti…* e mostra ciò che trova; `updater.CheckInBackground(cx)` mostra solo una versione più nuova e `updater.CheckDaily(cx)` lo fa al massimo una volta al giorno. `updater.Status(cx)` legge l'avanzamento in tempo reale di scaricamento e installazione su Linux e Android. Quando `automatic` è attivo, l'app controlla in questo modo su Linux, sulle build Android dirette e sulle build Apple App Store all'avvio e ogni volta che l'utente vi ritorna; un controllo che fallisce, ad esempio offline, viene ritentato un'ora dopo. Le build di sviluppo non si aggiornano mai. Nelle build Steam queste tre funzioni non fanno nulla.

`updater.CapabilityOf(cx)` segnala come si aggiorna questa copia senza effettuare una richiesta di rete: `ManagedSelf`, `ManagedPage`, `ManagedDevelopment`, `ManagedChannel`, `ManagedStore` (con il relativo nome `Store`) oppure `ManagedUnavailable`. Una build di sviluppo, un canale disabilitato o un'installazione da store produce una spiegazione specifica del motivo quando viene verificata; `core.UpdateCheck.Err` è riservato a errori come un feed non valido o un updater incluso che non riesce a caricarsi.

Leggi `updater.Status(cx)` all'interno di un binding per seguire `Capability`, `AutomaticChecks`, `AutomaticDownloads`, `Available`, `Notes` e `LastCheck`, e su Linux e Android anche `Phase`, `Loaded` e `Total` di un aggiornamento (`Fraction()` per una barra di avanzamento). `updater.SetAutomaticChecks(cx, on)` rende persistente la scelta dell'utente e modifica lo scheduler giornaliero a runtime. Sparkle e WinSparkle gestiscono le proprie preferenze; Linux, Android e iOS conservano la scelta in una partizione di archiviazione privata. `updater.SetAutomaticDownloads(cx, on)` è supportato solo su macOS, con valore predefinito `updates.automatic_downloads`; le altre piattaforme restituiscono falso e ignorano il setter. Le build non supportate e quelle gestite esternamente segnalano entrambe le impostazioni come false. WinSparkle segnala i metadati dell'aggiornamento trovato leggendo l'appcast dopo il callback di rilevamento; continua comunque a controllare l'installazione. Linux risolve all'avvio l'appartenenza a un pacchetto Debian o Arch e l'identità AppImage; tali copie segnalano `ManagedSelf`, mentre altre copie non impacchettate segnalano `ManagedPage` prima di qualsiasi verifica.
