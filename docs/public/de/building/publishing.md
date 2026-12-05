---
title: Veröffentlichen und Updates
description: Auf GitHub und itch.io veröffentlichen und Apps sich über Kanäle und gestaffelte Rollouts selbst aktualisieren lassen.
group: Erstellen und veröffentlichen
order: 86
---

## Auf GitHub veröffentlichen

Ein Desktop-Build schreibt `install.sh` und `install.ps1` nach `dist/releases`, die aus dem GitHub-Repository in `release.github` oder dem Git-Remote `origin` installieren. Lade die Dateien des Releases hoch:

```sh
gh release create v1.2.0 dist/releases/*.*
```

Nutzer installieren oder aktualisieren dann mit einer Zeile, die der Build ausgibt:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Die Skripte prüfen Prüfsummen und nutzen dann das Disk-Image, den Linux-Paketmanager oder den stillen Windows-Installer. `HELLO_VERSION=1.1.0` (der Name deiner App in Großbuchstaben) wählt ein Release.

## Auf itch.io veröffentlichen

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Mit gesetztem `BUTLER_API_KEY` baue und lade hoch:

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

Setze nach dem ersten Web-Upload auf itch.io den Spieltyp auf HTML ([Butler](https://itch.io/docs/butler/pushing.html)).

## Updates

`updates` lässt die App sich selbst aktualisieren, auf die Art jeder Plattform:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. Führe `nsgo keygen` aus. Committe den öffentlichen Schlüssel als `updates.key`; bewahre den geheimen in `NSGO_UPDATES_KEY` dort auf, wo Releases gebaut werden, etwa als CI-Secret.
2. Jeder Direkt-Build signiert seine Installer und schreibt `appcast-<target>.xml`, einen [Sparkle](https://sparkle-project.org)-Feed. Lade sie mit den Installern hoch.
3. `-release-notes notes.md` fügt der Update-Abfrage Versionshinweise hinzu.

| Plattform | Wie sie aktualisiert |
| --- | --- |
| macOS | Sparkle lädt das neue Disk-Image herunter, prüft und installiert es; das App-Menü bekommt Nach Updates suchen… |
| Windows | WinSparkle führt den neuen Installer still aus |
| Linux, Android | Die App lädt das Paket herunter, prüft es und installiert es mit Zustimmung des Nutzers |
| iOS | Der App Store aktualisiert sie |
| Web | `updater.Check` bietet an, eine neue Version neu zu laden |

### Release-Kanäle und gestaffelte Rollouts

- `-release-channel beta` bietet ein Release nur Nutzern an, die sich mit `updater.SetChannel(cx, "beta")` angemeldet haben. Pflege einen `feed`, der die Einträge der Kanäle zusammenführt.
- `-phased-rollout 24h` erreicht jeden Tag ein weiteres Siebtel der Nutzer; eine manuelle Prüfung bekommt es sofort. Windows hat keine gestaffelten Rollouts.

### Kanäle

Der Kanal entscheidet, wer die App aktualisiert. `-channel` überschreibt `updates.channel`:

| Kanal | Für | Updates |
| --- | --- | --- |
| `direct` | GitHub, deine Website, Homebrew und winget | Die App aktualisiert sich selbst |
| `store` | App-Stores und Flathub | Der Store ([Store-Pakete](stores.md)) |
| `steam` | Steam | Steam ([Depots](stores.md#steam-depots)) |
| `none` | Linux-Distributionen und Neupaketierer | Nichts |

Lade nie einen Direkt-Build in einen Store hoch. Direkt-Releases schreiben auch einen Homebrew-Cask und ein winget-Manifest nach `dist/releases`. Eine App, die ein Store, Flatpak oder TestFlight installiert hat, überlässt ihm die Updates.

### Aus der App prüfen

- `updater.Check(cx)` prüft jetzt, wie der Menüeintrag; `updater.CheckInBackground(cx)` meldet sich nur bei Neuem; `updater.CheckDaily(cx)` höchstens einmal am Tag.
- `updater.Status(cx)` folgt dem Zustand, einschließlich des Download-Fortschritts unter Linux und Android.
- `updater.SetAutomaticChecks` und `updater.SetChannel` behalten die Wahl des Nutzers.
- `updater.CapabilityOf(cx)` sagt, wie sich diese Kopie aktualisiert, ohne Netzwerkanfrage.

Entwicklungs-Builds aktualisieren sich nie.
