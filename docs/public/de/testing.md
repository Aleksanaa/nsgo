---
title: Testen
description: Eine App so testen, wie ein Nutzer sie verwendet, ohne Fenster oder in einem nativen Fenster.
group: Toolchain
order: 56
---

## Ein Test

`nsgotest` startet die App ohne Fenster. Ein Test findet Steuerelemente über Text, Rolle oder Test-ID und bedient sie wie ein Mensch:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

`TestMain` muss `nsgotest.Main` aufrufen, wodurch dieselben Tests auf echten Plattformen laufen können. Für Auf- und Abbau rund um die Tests nutze `MainFunc`:

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

Eine App, die mit einer Funktion gestartet wird, `nsgo.Run(func(app *core.Scope) {...})`, testest du mit `nsgotest.StartApp`. Ein Agent kann auch [einen Test für dich aufzeichnen](debugging.md#einen-test-aufzeichnen).

## Views finden

| Selektor | Findet |
| --- | --- |
| `text:Save` | Eine View, die diesen Text zeigt |
| `id:save` | Die `TestID` einer View |
| `role:header Inbox` | Eine Rolle, mit Namen |
| `label:Delete` | Ein barrierefreies Label |
| `id:list >> text:Milk` | Einen Treffer innerhalb eines anderen |

`app.Find` gibt den einen Treffer zurück, `app.Exists` prüft, und `app.Texts` listet Text.

## Schritte

- **Drücken und tippen**: `Press`, `DoublePress`, `LongPress`, `Type`, `Clear`, `Key("mod+a")`.
- **Zeiger**: `Hover`, `RightClick`, `Drag`, `DragTo`, `Pan`, `Pinch`, `Scroll`, `ScrollIntoView`.
- **Fokus**: `Focus`, dann `Key("Return")`.
- **Menüs und Hinweise**: `ChooseMenu`, `ChoosePopup`; `Alerts()` listet Hinweise und `Answer` wählt eine Aktion. Ein unbeantworteter Hinweis bekommt seine Abbrechen-Aktion.
- **Fenster**: `Surfaces()` listet Fenster, Panels und Tray-Icons; `Surface("title:Settings")` handelt auf einem. `CloseWindow` und `RequestQuit` testen das Schließen.
- **System**: `OpenLinks`, `ReceiveShare`, `DropFiles`, `DragFilesOut` und die Anfragen der App, etwa `app.Shares`.
- **Gamecontroller**: `ConnectGamepad`, `SetGamepadButton` und `SetGamepadAxis`.
- **Von der Seite der App**: `app.Post(fn)` führt Code auf der Goroutine der App aus.

Jeder Schritt wartet, bis die App zur Ruhe kommt und ihre Animationen enden.

### Attrappen

- `nsgotest.NewHTTPTransport` beantwortet HTTP-Anfragen im Prozess, ohne Fenster und im Web.
- `nsgotest.Storage` startet mit gespeicherten Daten; `nsgotest.Environment` setzt Plattform, Erscheinungsbild, Idiom und mehr; `nsgotest.Locale` und `nsgotest.Idiom` setzen eine Sache.
- Läufe ohne Fenster nutzen das Telefon-Idiom; übergib `nsgotest.Idiom(core.IdiomDesktop)` für Desktop-Layouts.

## Zeit

Die App läuft auf einer Testuhr, die am 2026-01-01 beginnt und sich nur bewegt, wenn der Test sie bewegt. `app.Advance(d)` führt Timer bei Fälligkeit aus. `app.FastForward(d)` springt vor.

- Miss Zeit in der App mit `cx.Now()` und `cx.WallTime()`, nicht `time.Now()`, damit Tests sie verschieben können.
- Warte auf Arbeit anderer Goroutinen mit `app.WaitFor`, `WaitForGone` oder `WaitUntil`; ihre Timeouts sind Echtzeit.
- `nsgotest.WallTime(t0)` setzt das heutige Datum, für Bildschirme, die davon abhängen.
- `nsgotest.ManualFrames()` stoppt Animationen, damit du sie mit `Advance` mittendrin untersuchen kannst.

## Die Tests ausführen

```sh
nsgo test
```

- `-run` wählt Tests; `-failfast` stoppt beim ersten Fehlschlag.
- `-junit report.xml` schreibt einen Bericht; `-trace` gibt die Updates jedes Schritts aus.
- `-bench` führt Benchmarks aus; `-json` reicht die Ausgabe von `go test` durch.
- `nsgo test . ./cmd/...` nimmt Paketmuster; ohne testet es alles darunter.
- Flags nach `--` gehen an `go test`: `nsgo test ./pkg -- -count=3`.
- `-timeout 20m` vor dem Pfad setzt das Zeitlimit von Go pro Paket; `-timeout 0` schaltet es aus. Ohne Angabe gilt der Standardwert von Go. Ein nachfolgendes `-- -timeout=30m` hat Vorrang.
- Fuzze mit `nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`.

Berühre Signale und Scopes nur von der Goroutine der App; nutze `cx.Post` aus Workern. Tests fangen Verstöße ab.

## Auf einer Plattform ausführen

Dieselben Tests laufen in einem echten Fenster, mit der eigenen Eingabe der Plattform:

```sh
nsgo test -target macos
```

Ziele: `macos`, `windows`, `linux`, `web`, `ios`, `ios_simulator`, `tvos_simulator`, `watchos_simulator`, `android` oder `all`.

- `app.Screenshot("en/library")` speichert ein PNG unter `.nsgo/test/screenshots/<target>/`. `app.Capture()` gibt das Bild zurück.
- Testfenster stehlen der App, in der du arbeitest, nicht den Fokus. `-activate` erlaubt es, wenn ein Test es braucht.
- Auf Telefonen werden Tests neben deiner App installiert und danach entfernt.
- `-timeout` setzt die Frist jedes Tests, standardmäßig drei Minuten.
- `-env KEY=VALUE` reicht eine Variable an die Tests weiter, auch auf einem Telefon.
- `nsgotest.Measure()` läuft auf der echten Uhr, um Geschwindigkeit zu messen; `app.Mark` beschriftet Messwerte und `nsgotest.ProcessMemory()` liest den Speicher.
- In einer Webansicht sendet `page.SendInput(core.WebClick(...))` echte Klicks und Tasten; `Env.CanSendWebInput` sagt, was die Plattform unterstützt.

Setze die Flags von NSGo vor das Verzeichnis: `nsgo test -target web ./app`.

## Zeichnungen ohne Fenster

`nsgotest.Render` macht aus der aufgezeichneten Zeichnung einer Leinwand ein Bild, ohne Fenster, um Pixel zu vergleichen:

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` nutzt auf Desktops die echten Textmetriken des Systems.
- `GPUReadPixels` liest die Pixel einer GPU-View; die Software-GPU ist auf einer Architektur exakt, erlaube also zwischen Rechnern eine kleine Toleranz.
- `nsgotest.NoGPU()` testet den Rückfall ohne GPU.
- `nsgotest.TranslateShader` prüft, dass ein Shader für jedes Backend kompiliert.

## Widgets und Live Activities

`nsgotest.Widgets(true)` zeichnet auf, was die App veröffentlicht; `app.Widgets()` liest die Zeitleisten. `nsgotest.LiveActivities(true)` zeichnet Live Activities auf; `app.LiveActivities()` liest sie. `false` testet den Fall, dass sie nicht verfügbar sind.

## Medienberichte

`app.Play(selector, core.VideoInfo{Duration: time.Second})` meldet ein geladenes Video. `app.NowPlaying()` liest, was die App an die Mediensteuerung des Systems veröffentlicht hat, und `app.MediaCommand` sendet ihr einen Befehl.

## TSX-Tests

Die `*.test.tsx`-Dateien einer NSGo-TSX-App laufen mit ihren Go-Tests; siehe [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
