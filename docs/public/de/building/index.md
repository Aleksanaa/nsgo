---
title: Bauen
description: Die Release-Pakete einer App für jedes Ziel bauen und finden, was zu verteilen ist.
group: Erstellen und veröffentlichen
order: 30
---

```sh
go tool nsgo build
```

`build` schreibt für jedes in `nsgo.yaml` aufgeführte Ziel ein gestripptes Release-Paket nach `dist/<name>-<version>-<target>`: eine `.app`, eine `.ipa`, eine `.apk`, Verzeichnisse für Windows und Linux oder eine Website. `-target` ersetzt diese Liste, und `all` steht für alle Ziele, die nur Go und Xcode benötigen; ergänzen Sie `android_x64`, wenn ein Android NDK installiert ist, sowie `miniprogram` (oder einzeln `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay` bzw. `miniprogram_douyin`) für [Mini-Programme](../extensions.md), `minigame` (oder einzeln `minigame_wechat` bzw. `minigame_douyin`) für [Mini-Spiele](../extensions.md) und `harmonyos` für [HarmonyOS](../extensions.md), alle experimentell. `-run` startet das für diesen Rechner gebaute Paket oder installiert es auf dem iPhone, Simulator oder Android-Gerät, das `-device` auswählt.

Alles zur Auslieferung landet in `dist/releases` – dem einzigen Verzeichnis, in das Sie schauen müssen:

| In `dist/releases` | Inhalt |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Installer](installers.md) für macOS, Windows und Linux |
| `*.AppImage.zsync` | Delta-Update-Steuerdateien für AppImageUpdate und kompatible Launcher |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | Die iOS-, tvOS- und Android-Pakete für die Stores oder Geräte |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` und `flatpak/` | Die [Store-Pakete](stores.md) eines `store`-Builds |
| `install.sh`, `install.ps1` | Skripte zur Installation der App aus [GitHub-Releases](publishing.md#auf-github-veröffentlichen) |
| `appcast-<target>.xml` | Die Feeds, die Apps zur [Aktualisierung](publishing.md#updates) lesen |
| `homebrew/<name>.rb`, `winget/` | Direkte [Homebrew-Cask- und winget-Manifeste](publishing.md#kanäle) |
| `*-web.zip` | Die Website zum Entpacken und direkten Ausliefern |
| `miniprogram/<platform>/` | Das Projekt jedes Mini-Programms zum Hochladen über das jeweilige Entwicklerwerkzeug |

Jede Datei heißt `<name>-<version>-<system>-<arch>`, etwa `hello-1.2.0-windows-x64-setup.exe`, sodass Nutzende auf einer Release-Seite direkt die für ihr System passende Datei finden, und liegt neben einer zugehörigen `.sha256`-Datei. Ein Build einer anderen Version leert das Verzeichnis zuvor; Builds derselben Version – auch von anderen Maschinen – ergänzen es. Die Pakete für Simulatoren und watchOS bleiben in ihren Verzeichnissen `dist/<name>-<version>-<target>`.

Die Website enthält `.wasm.br` und `.wasm.gz`, sofern diese kleiner als das Originalmodul sind. Aktivieren Sie vorkomprimierte Dateien auf Hosts, die diese unterstützen. Liefern Sie sie unter der ursprünglichen `.wasm`-URL mit `Content-Type: application/wasm`, dem passenden `Content-Encoding` und `Vary: Accept-Encoding` aus. Das Originalmodul funktioniert auf jedem statischen Host. [Veröffentlichen im Web](../web.md) behandelt semantische Überschriften, Browser-Links, seitenspezifische Metadaten und das Laden über CDNs.

## Terminal

Führen Sie die App in einem interaktiven Terminal mit `go tool nsgo dev -target tui` aus. `go tool nsgo test -target tui` führt ihre Tests dort über `nsgotest.Main` aus, eine Anwendung pro Testprozess. Das Terminal bestimmt die Größe: Eine Zelle entspricht 8 mal 16 Layout-Punkten. Wählen Sie die Styles Ihrer Anwendung explizit; Komponenten behalten ihre gewohnten Formen und Größen. `examples/tui` demonstriert Felder, Buttons, Tastaturkürzel und Größenänderungen.

Erstellen Sie eine Konsolenanwendung mit `go tool nsgo build -target tui_macos_arm64` oder dem passenden `tui_macos_x64`, `tui_windows_arm64`, `tui_windows_x64`, `tui_linux_arm64` oder `tui_linux_x64`. Die Build-/Check-Gruppe `tui` umfasst alle sechs, und `all` umfasst sie ebenfalls. Jedes Paketverzeichnis enthält die ausführbare Datei und Ressourcen; es hat keinen GUI-Installer. Alle sechs bauen allein mit Go, mit einer Ausnahme: Ein macOS-Terminal-Build, der ein Paket mit deklarierten macOS-Bibliotheken einbindet, signiert diese auf einem Mac ad hoc; auf anderen Systemen liefert er sie wie veröffentlicht aus und verlangt, dass eine arm64-Bibliothek bereits signiert ist.

Das Backend unterstützt Zellentext, Hintergründe, durchgezogene Rahmen, Clipping, Scrollen, Fokus und Textbearbeitung. Es verwendet Schriftart und Farben des Terminals; Control ist `mod`, auch auf dem Mac. Strg+C kopiert innerhalb eines Editors und beendet das Programm, wenn kein Binding oder Editor es abfängt. Bracketed Paste fügt Text ein, ohne Tastaturkürzel auszulösen, und die Zwischenablage ist prozesslokal. Canvas, Bilder, Medien, nativ gehostete Komponenten, Systemmenüs/-hinweise, Animationen, Zoom, bidirektionales Shaping, Auslassungspunkte am Anfang/in der Mitte und eine System-Zwischenablage-Brücke sind noch nicht implementiert. `base/terminal` bleibt das in einer GUI-Anwendung eingebettete Terminal-Steuerelement.

Solange `nsgo dev` das Terminal belegt, gehen Werkzeug- und Anwendungsdiagnosen nach `.nsgo/tui.log`. Beim Beenden werden Bildschirm, Cursor und Terminalmodi wiederhergestellt, bevor zur Shell zurückgekehrt wird. Terminal-Test-Screenshots rastern die Zellen mit einer festen portablen Schriftart, statt den Emulator abzufotografieren; nutzen Sie Text-Assertions für Unicode-Glyphen, die in dieser Schrift fehlen.

## Lizenzhinweise

`nsgo build` legt `THIRD_PARTY_NOTICES.txt` in den Ressourcen des eigenständigen Pakets ab. Es enthält die Lizenztexte der von diesem Ziel verwendeten Go-Module, der Go-Laufzeit sowie von NSGos gebündelter Java- oder JavaScript-Laufzeit. Web-Builds benennen die Datei wie andere Ressourcen anhand ihres Inhalts. Verwenden Sie `core.ThirdPartyNotices()`, um denselben Text in einem Credits-Bildschirm in der App anzuzeigen. Die Funktion liefert in der Entwicklung, in Tests und in Builds eingebetteter Bibliotheken einen leeren String zurück. [Deklarationen nativer Bibliotheken](../native-libraries.md) fügen ihre ursprünglichen Lizenztexte denselben Hinweisen hinzu.

Standardmäßig lässt eine unbekannte oder fehlende Drittanbieterlizenz den Build fehlschlagen, und eine erkannte Copyleft-Lizenz gibt eine Warnung aus. Module, die im Go-Workspace der App (`go.work`) aufgeführt sind, werden wie eigener Code zusammen mit dem eigenen Modul der App behandelt: Alle darin enthaltenen Lizenzdateien werden eingebunden, und sie lösen keine Drittanbieterprüfungen aus. Setzen Sie jede der beiden Regeln auf `error` oder `warn`. Die `allow`-Liste nimmt exakte Modulpfade von beiden Regeln aus und behält alle vom Build gefundenen Lizenztexte bei.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## In eine andere App einbetten

`-embed` paketiert die App für eine eigene iOS- oder Android-App: ein XCFramework (oder mit `-dynamic` dynamische Frameworks) bzw. ein AAR, dessen `NSGoView` oder `NsgoView` die App anzeigt. Go-Desktop-Programme zeigen Apps mit `nsgo.NewView` an, und Webseiten mit `nsgo.js` der Website, deren Host der der Seite ist oder der in `web.host` in `nsgo.yaml` genannte. `examples/embed-*` im Repository zeigt jede Variante; [Einbetten](../embedding.md) behandelt die Host-Seite.
