---
title: Pubblicazione e aggiornamenti
description: Pubblica su GitHub e itch.io, e lascia che le app si aggiornino da sé tramite canali e rilasci graduali.
group: Compilazione e rilascio
order: 86
---

## Pubblicare su GitHub

Una build desktop scrive `install.sh` e `install.ps1` in `dist/releases`, che installano dal repository GitHub di `release.github`, o dal remote Git `origin`. Carica i file della release:

```sh
gh release create v1.2.0 dist/releases/*.*
```

Gli utenti installano o aggiornano con una riga, che la build stampa:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Gli script verificano i checksum, poi usano l'immagine disco, il gestore di pacchetti Linux o l'installer Windows silenzioso. `HELLO_VERSION=1.1.0` (il nome della tua app in maiuscolo) sceglie una release.

## Pubblicare su itch.io

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Con `BUTLER_API_KEY` impostato, compila e carica:

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

Dopo il primo caricamento web, imposta il tipo di gioco su HTML su itch.io ([Butler](https://itch.io/docs/butler/pushing.html)).

## Aggiornamenti

`updates` fa sì che l'app si aggiorni da sé, alla maniera di ogni piattaforma:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. Esegui `nsgo keygen`. Fai commit della chiave pubblica come `updates.key`; tieni quella segreta in `NSGO_UPDATES_KEY` dove si compilano le release, come un secret della CI.
2. Ogni build diretta firma i suoi installer e scrive `appcast-<target>.xml`, un feed [Sparkle](https://sparkle-project.org). Caricali con gli installer.
3. `-release-notes notes.md` aggiunge note di rilascio alla richiesta di aggiornamento.

| Piattaforma | Come si aggiorna |
| --- | --- |
| macOS | Sparkle scarica, verifica e installa la nuova immagine disco; il menu dell'app riceve Verifica aggiornamenti… |
| Windows | WinSparkle esegue il nuovo installer in silenzio |
| Linux, Android | L'app scarica e verifica il pacchetto, poi lo installa con il consenso dell'utente |
| iOS | La aggiorna l'App Store |
| Web | `updater.Check` propone di ricaricare una nuova versione |

### Canali di rilascio e rilasci graduali

- `-release-channel beta` offre una release solo agli utenti che hanno aderito con `updater.SetChannel(cx, "beta")`. Mantieni un `feed` che unisce le voci dei canali.
- `-phased-rollout 24h` raggiunge ogni giorno un settimo di utenti in più; una verifica manuale la ottiene subito. Windows non ha rilasci graduali.

### Canali

Il canale decide chi aggiorna l'app. `-channel` sostituisce `updates.channel`:

| Canale | Per | Aggiornamenti |
| --- | --- | --- |
| `direct` | GitHub, il tuo sito, Homebrew e winget | L'app si aggiorna da sé |
| `store` | Store di app e Flathub | Lo store ([pacchetti per gli store](stores.md)) |
| `steam` | Steam | Steam ([depot](stores.md#depot-di-steam)) |
| `none` | Distribuzioni Linux e reimpacchettatori | Nulla |

Non caricare mai una build diretta su uno store. Le release dirette scrivono anche un cask Homebrew e un manifest winget in `dist/releases`. Un'app installata da uno store, Flatpak o TestFlight lascia a loro gli aggiornamenti.

### Verificare dall'app

- `updater.Check(cx)` verifica ora, come la voce di menu; `updater.CheckInBackground(cx)` parla solo se c'è qualcosa di nuovo; `updater.CheckDaily(cx)` al massimo una volta al giorno.
- `updater.Status(cx)` segue lo stato, compreso l'avanzamento del download su Linux e Android.
- `updater.SetAutomaticChecks` e `updater.SetChannel` conservano le scelte dell'utente.
- `updater.CapabilityOf(cx)` dice come si aggiorna questa copia, senza richieste di rete.

Le build di sviluppo non si aggiornano mai.
