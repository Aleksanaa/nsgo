---
title: Installer
description: Immagini disco, installer Windows e pacchetti Linux per desktop, e i programmi da riga di comando distribuiti accanto all’app.
group: Compilazione e rilascio
order: 33
---

Per i target desktop, `build` scrive i file da cui gli utenti installano l'app in `dist/releases`, ciascuno con un checksum `.sha256`:

| Target | Installer |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`, un'immagine disco che mostra l'app, una freccia e un collegamento ad Applications su cui trascinarla, firmata con `sign.identity` e [notarizzata](signing.md#notarizzazione) |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`, un installer nativo di Windows che installa per l'utente, di nuovo nella cartella scelta dall'utente in precedenza, chiudendo l'app se è in esecuzione, con un collegamento nel menu Start, uno facoltativo sul desktop e un programma di disinstallazione che rimuove solo ciò che ha installato, [firmato con `sign.certificate`](signing.md#firmare-i-pacchetti-windows) laddove l'app firma i pacchetti Windows; `windows.command_line` installa anche il file compagno `.com` e aggiunge la cartella dell'app al `Path` dell'utente, così le console aperte dopo l'installazione eseguono il comando dell'app, mentre Win+R, che trova anch'esso il file compagno, avvia l'app e chiude la console aperta; il programma di disinstallazione rimuove la cartella da `Path` solo se è stato un installer ad aggiungerla, mai una voce preesistente |
| Linux | `<name>-<version>-linux-<arch>.deb` per Debian e Ubuntu, e `<name>-<version>-linux-<arch>.pkg.tar.gz` per Arch Linux, che installano l'app in `/opt/<slug>` con un comando, i collegamenti ai suoi [comandi](#comandi), la voce desktop e l'icona (il pacchetto Arch include `.MTREE` per `pacman -Qkk`), e `<name>-<version>-linux-<arch>.AppImage`, che gira su qualsiasi distribuzione senza installazione |

Il programma di installazione e il programma di disinstallazione per Windows si compilano con il solo Go, su qualsiasi sistema, e usano le finestre di dialogo native di Windows. Parlano le lingue dei cataloghi dell'app per cui dispongono dei testi, incluso il cinese semplificato e tradizionale, scegliendo la lingua dell'interfaccia di sistema; `/LANG=<LCID>` ne sceglie una per una singola esecuzione, ad esempio `/LANG=2052` per il cinese semplificato. `/S` installa o disinstalla in modalità silenziosa, un `/D=<folder>` finale sceglie la cartella, spazi inclusi, e `/RELAUNCH` apre l'app dopo un aggiornamento. Senza `/D`, un aggiornamento installa nella cartella dell'installazione che sostituisce. `-installers=false` o `build.installers: false` compila soltanto i pacchetti.

Gli installer accettano immagini e icone proprie dell'app; altrimenti ciascuna usa l'icona dell'app o l'immagine integrata:

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

Un PNG di sfondo accompagnato da un gemello di dimensioni doppie, come `DMGBackground@2x.png`, rimane nitido sugli schermi Retina. L'icona dell'app si trova a un quarto dal bordo sinistro, Applications a un quarto dal bordo destro, ciascuna con il proprio nome centrato verticalmente, dove l'immagine integrata disegna la freccia; lascia spazio per essi se usi uno sfondo personalizzato. I pacchetti Linux non hanno immagini proprie; installano l'icona dell'app.

I pacchetti Linux installano anche i metadati AppStream dell'app, `/usr/share/metainfo/<id>.metainfo.xml`, tramite cui i software center la elencano, scritti a partire da `linux.summary`, `linux.license`, se impostato, e i nomi dell'app, con `Utility` come categoria quando `linux.categories` non ne nomina alcuna; l'AppImage li conserva nella propria directory AppDir `usr/share`, accanto a un collegamento alla sua voce desktop in `usr/share/applications`, richiamata dai metadati. I file letti dal sistema da `/usr/share`, come metadati più ricchi, ulteriori voci desktop, completamenti della shell o pagine di manuale, vanno nella directory indicata da `linux.share`, relativa a `nsgo.yaml`: i pacchetti `.deb` e Arch installano il relativo albero sotto `/usr/share`, e l'AppImage sotto la propria `usr/share` di AppDir. Il suo `metainfo/<id>.metainfo.xml` sostituisce quello scritto da NSGo, e un file in un percorso che il pacchetto scrive già da sé, come la voce desktop o l'icona dell'app, fa fallire la build. I file in `resources/`, qualunque sia il nome, rimangono accanto all'eseguibile in `/opt/<slug>`, e i Flatpak delle build per gli store utilizzano esclusivamente i metadati di NSGo.

L'AppImage richiede FUSE, presente nella maggior parte delle distribuzioni, e utilizza GTK 4 dal sistema, come fanno i pacchetti; il suo runtime viene scaricato una sola volta nella cache utente.

Le AppImage incorporano un localizzatore `gh-releases-zsync` utilizzando `release.github` o il remote GitHub `origin`, selezionando l'ultima release stabile e l'architettura di questa app. Carica ogni `.AppImage` insieme al file `.AppImage.zsync` generato. Per un altro host, imposta `linux.appimage_update` su `zsync|https://example.com/latest.AppImage.zsync`, un URL stabile servito con supporto per i range HTTP; accetta anche `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync` per un canale prerelease. Una stringa vuota esplicita disabilita il rilevamento incorporato; senza un repository GitHub o un localizzatore configurato resta anch'esso vuoto. Il file `.zsync` viene comunque generato, separatamente dall'appcast firmato.

## Comandi

Un'app può distribuire programmi a riga di comando accanto al proprio eseguibile desktop, come una CLI che opera sui dati dell'app. Elencali sotto `commands`, ciascuno compilato da un pacchetto Go `main`:

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

Un nome è composto da lettere, cifre, `-` e `_`, e non può coincidere, indipendentemente da maiuscole o minuscole, con l'eseguibile dell'app, il suo comando Linux, `Uninstall`, `AppRun` o un altro comando. `macos_universal` unisce le due build macOS di ciascun comando, esattamente come unisce quelle dell'app.

Un pacchetto effettua il link con `build.ldflags` e `-ldflags`, poi con i propri `ldflags`, i cui valori `-X` prevalgono, infine con l'identità dell'app, così `core.App()` fornisce al comando nome, ID, versione e numero di build di `nsgo.yaml`, proprio come li fornisce all'app. Un comando che non importa `core` riceve la versione tramite `-X`, come `-ldflags "-X main.version=1.2.0"` su `build`, accettato sia dall'app sia dai suoi comandi.

| Pacchetto | Comandi |
| --- | --- |
| macOS | In `Contents/MacOS`, firmati prima dell'app così com'è, come `<id>.<command>`: firma ad hoc, oppure con `sign.identity`, hardened runtime e marca temporale, così l'app supera la [notarizzazione](signing.md#notarizzazione), ma senza gli entitlement dell'app. L'immagine disco non mette nulla su `PATH`; il [cask Homebrew](publishing.md#canali) collega ciascun comando e un utente può creare autonomamente un collegamento a `/Applications/<name>.app/Contents/MacOS/<command>` |
| Windows | `<command>.exe` accanto a `<name>.exe`, [firmato](signing.md#firmare-i-pacchetti-windows) così com'è, installato dall'installer e rimosso dal relativo programma di disinstallazione; con `windows.path` l'installer aggiunge inoltre la cartella al `Path` dell'utente, come fa `windows.command_line`, così le console aperte dopo l'installazione trovano i comandi. Un comando rinominato o rimosso da un aggiornamento resta nella cartella, così come qualsiasi file non più distribuito dall'app, poiché il programma di disinstallazione rimuove solo ciò che la sua versione ha installato |
| Linux | In `/opt/<slug>` con un collegamento `/usr/bin/<command>` di cui il pacchetto `.deb` e quello Arch sono proprietari, così la rimozione del pacchetto lo rimuove e dpkg e pacman rifiutano l'installazione sopra il file di un altro pacchetto; l'AppImage li conserva accanto all'app e non mette nulla su `PATH` |

Gli installer, i rispettivi checksum e gli appcast di [aggiornamento](publishing.md#aggiornamenti) trasportano i comandi come trasportano gli altri file dell'app, così un aggiornamento li sostituisce insieme all'app. I [pacchetti per gli store](stores.md) li omettono, poiché la sandbox del Mac App Store, l'MSIX e il Flatpak eseguono solo l'eseguibile proprio dell'app.
