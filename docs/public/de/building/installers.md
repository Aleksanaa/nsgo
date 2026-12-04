---
title: Installer
description: Disk-Images, Windows-Setups und Linux-Pakete für den Desktop sowie die Kommandozeilenprogramme, die neben der App ausgeliefert werden.
group: Erstellen und veröffentlichen
order: 33
---

Für die Desktop-Ziele schreibt `build` die Dateien, mit denen Nutzende die App installieren, nach `dist/releases`, jeweils mit einer `.sha256`-Prüfsumme:

| Zielplattform | Installer |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`, ein Disk-Image mit der App, einem Pfeil und einem Link zum Programme-Ordner zum Hinüberziehen, signiert mit `sign.identity` und [notarisiert](signing.md#notarisieren) |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`, ein nativer Windows-Installer, der für die nutzende Person installiert – bei erneutem Ausführen im zuvor gewählten Ordner, wobei eine laufende App geschlossen wird –, mit Startmenü-Verknüpfung, optionaler Desktop-Verknüpfung und einem Uninstaller, der nur entfernt, was er selbst installiert hat, [signiert mit `sign.certificate`](signing.md#windows-pakete-signieren), wo die App Windows-Pakete signiert; `windows.command_line` installiert zusätzlich den `.com`-Begleiter und trägt den Ordner der App in `Path` der nutzenden Person ein, sodass nach der Installation geöffnete Konsolen den App-Befehl ausführen, während Win+R – das den Begleiter ebenfalls findet – die App startet und die geöffnete Konsole schließt; der Uninstaller entfernt den Ordner nur dann aus `Path`, wenn ihn ein Installer hinzugefügt hat, niemals einen selbst angelegten Eintrag |
| Linux | `<name>-<version>-linux-<arch>.deb` für Debian und Ubuntu sowie `<name>-<version>-linux-<arch>.pkg.tar.gz` für Arch Linux, die die App in `/opt/<slug>` samt Befehl, Links auf ihre [Befehle](#befehle), Desktop-Eintrag und Icon installieren (das Arch-Paket enthält `.MTREE` für `pacman -Qkk`), sowie `<name>-<version>-linux-<arch>.AppImage`, das auf jeder Distribution ohne Installation läuft |

Setup und Uninstaller für Windows bauen allein mit Go auf jedem System und verwenden native Windows-Dialoge. Sie sprechen diejenigen Sprachen aus den App-Katalogen, für die sie Texte haben – einschließlich vereinfachtem und traditionellem Chinesisch –, und wählen die Sprache der Systemoberfläche; `/LANG=<LCID>` wählt eine Sprache für einen einzelnen Aufruf, etwa `/LANG=2052` für vereinfachtes Chinesisch. `/S` installiert oder deinstalliert still, ein abschließendes `/D=<folder>` wählt den Ordner, auch mit Leerzeichen, und `/RELAUNCH` öffnet die App nach einem Update. Ohne `/D` installiert ein Upgrade in den Ordner der Installation, die es ersetzt. `-installers=false` oder `build.installers: false` baut ausschließlich die Pakete.

Die Installer übernehmen eigene Bilder und Icons der App; andernfalls wird jeweils das App-Icon oder das eingebaute Bild verwendet:

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

Ein Hintergrund-PNG mit einem Zwilling in doppelter Größe, etwa `DMGBackground@2x.png`, bleibt auf Retina-Bildschirmen scharf. Das Icon der App sitzt ein Viertel von links, der Programme-Ordner ein Viertel von rechts, jeweils mit seinem Namen vertikal zentriert dort, wo das eingebaute Bild seinen Pfeil zeichnet; lassen Sie in einem eigenen Hintergrund dafür Platz. Die Linux-Pakete haben keine eigenen Bilder; sie installieren das App-Icon.

Die Linux-Pakete installieren außerdem die AppStream-Metadaten der App unter `/usr/share/metainfo/<id>.metainfo.xml`, anhand derer Software-Center sie auflisten – erstellt aus `linux.summary`, `linux.license` (falls gesetzt) und den Namen der App, mit `Utility` als Kategorie, wenn `linux.categories` keine angibt; das AppImage legt sie im `usr/share` seines AppDir ab, neben einem Link zu seinem Desktop-Eintrag in `usr/share/applications`, den die Metadaten benennen. Dateien, die das System aus `/usr/share` liest – etwa ausführlichere Metadaten, weitere Desktop-Einträge, Shell-Vervollständigungen oder Handbuchseiten –, gehören in das Verzeichnis, das `linux.share` relativ zu `nsgo.yaml` angibt: Das `.deb`- und Arch-Paket installieren dessen Baum unter `/usr/share` und das AppImage unter `usr/share` seines AppDir. Dessen `metainfo/<id>.metainfo.xml` ersetzt die von NSGo geschriebene Datei, und eine Datei an einem Pfad, den das Paket selbst schreibt – wie der Desktop-Eintrag oder das Icon der App –, lässt den Build fehlschlagen. Dateien in `resources/` bleiben unabhängig von ihrem Namen neben der ausführbaren Datei in `/opt/<slug>`, und die Flatpaks der Store-Builds verwenden ausschließlich NSGos Metadaten.

Das AppImage benötigt FUSE, das die meisten Distributionen mitbringen, und bezieht GTK 4 wie die Pakete vom System; seine Laufzeitumgebung wird einmalig in den Benutzer-Cache heruntergeladen.

AppImages betten einen `gh-releases-zsync`-Locator mithilfe von `release.github` oder dem GitHub-Remote `origin` ein und wählen das neueste stabile Release sowie die Architektur dieser App. Laden Sie jedes `.AppImage` zusammen mit seiner erzeugten `.AppImage.zsync`-Datei hoch. Für einen anderen Host setzen Sie `linux.appimage_update` auf `zsync|https://example.com/latest.AppImage.zsync`, eine stabile URL mit HTTP-Range-Unterstützung; außerdem wird `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync` für einen Vorab-Kanal akzeptiert. Ein expliziter leerer String deaktiviert die eingebettete Erkennung; ohne GitHub-Repository oder konfigurierten Locator bleibt sie ebenfalls leer. Die `.zsync`-Datei wird dennoch erzeugt – getrennt vom signierten Appcast.

## Befehle

Eine App kann Kommandozeilenprogramme neben ihrer Desktop-Ausführungsdatei mitliefern, etwa ein CLI, das auf den Daten der App arbeitet. Listen Sie sie unter `commands` auf, jeweils gebaut aus einem Go-`main`-Paket:

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

Ein Name besteht aus Buchstaben, Ziffern, `-` und `_` und darf in keiner Groß-/Kleinschreibung mit der ausführbaren Datei der App, ihrem Linux-Befehl, `Uninstall`, `AppRun` oder einem anderen Befehl übereinstimmen. `macos_universal` führt die beiden macOS-Builds jedes Befehls zusammen, genau wie die der App.

Ein Paket linkt mit `build.ldflags` und `-ldflags`, dann mit seinen eigenen `ldflags`, deren `-X`-Werte gewinnen, und schließlich mit der Identität der App, sodass `core.App()` dem Befehl Name, ID, Version und Build-Nummer aus `nsgo.yaml` liefert – genau wie der App selbst. Ein Befehl, der `core` nicht importiert, erhält die Version per `-X`, etwa `-ldflags "-X main.version=1.2.0"` bei `build`, das sowohl die App als auch ihre Befehle übernehmen.

| Paket | Befehle |
| --- | --- |
| macOS | In `Contents/MacOS`, vor der App genauso wie diese signiert, als `<id>.<command>`: ad hoc oder mit `sign.identity`, Hardened Runtime und Zeitstempel, sodass die App [notarisiert](signing.md#notarisieren) wird – jedoch ohne die Entitlements der App. Das Disk-Image legt nichts in `PATH` ab; der [Homebrew-Cask](publishing.md#kanäle) verlinkt jeden Befehl, und Nutzende können `/Applications/<name>.app/Contents/MacOS/<command>` selbst verlinken |
| Windows | `<command>.exe` neben `<name>.exe`, genauso wie diese [signiert](signing.md#windows-pakete-signieren), vom Installer installiert und vom Uninstaller entfernt; mit `windows.path` trägt der Installer den Ordner zusätzlich in `Path` der nutzenden Person ein – wie `windows.command_line` –, sodass nach der Installation geöffnete Konsolen die Befehle finden. Ein Befehl, den ein Update umbenennt oder entfernt, bleibt im Ordner – wie jede Datei, die die App nicht mehr ausliefert –, da der Uninstaller nur entfernt, was seine Version installiert hat |
| Linux | In `/opt/<slug>` mit einem `/usr/bin/<command>`-Link, der dem `.deb`- und Arch-Paket gehört, sodass das Entfernen des Pakets ihn entfernt und `dpkg` sowie `pacman` sich weigern, über das Paket eines anderen zu installieren; das AppImage führt sie neben der App mit und legt nichts in `PATH` ab |

Die Installer, ihre Prüfsummen und die [Update](publishing.md#updates)-Appcasts umfassen die Befehle wie die übrigen Dateien der App, sodass ein Update sie zusammen mit der App ersetzt. [Store-Pakete](stores.md) lassen sie weg, da die Sandbox des Mac App Store, das MSIX und das Flatpak nur die eigene ausführbare Datei der App ausführen.
