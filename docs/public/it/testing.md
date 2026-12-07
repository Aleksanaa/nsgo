---
title: Test
description: Testa un'app come la usa un utente, senza finestra o in una finestra nativa.
group: Strumenti
order: 56
---

## Un test

`nsgotest` avvia l'app senza finestra. Un test trova i controlli per testo, ruolo o ID di test e li usa come una persona:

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

`TestMain` deve chiamare `nsgotest.Main`, che permette agli stessi test di girare su piattaforme reali. Per preparare e pulire attorno ai test, usa `MainFunc`:

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

Un'app avviata con una funzione, `nsgo.Run(func(app *core.Scope) {...})`, si testa con `nsgotest.StartApp`. Un agente può anche [registrare un test](debugging.md#registrare-un-test) per te.

## Trovare le viste

| Selettore | Trova |
| --- | --- |
| `text:Save` | Una vista che mostra quel testo |
| `id:save` | Il `TestID` di una vista |
| `role:header Inbox` | Un ruolo, con un nome |
| `label:Delete` | Un'etichetta accessibile |
| `id:list >> text:Milk` | Una corrispondenza dentro un'altra |

`app.Find` restituisce l'unica corrispondenza, `app.Exists` verifica, e `app.Texts` elenca il testo.

## Passi

- **Premere e scrivere**: `Press`, `DoublePress`, `LongPress`, `Type`, `Clear`, `Key("mod+a")`.
- **Puntatore**: `Hover`, `RightClick`, `Drag`, `DragTo`, `Pan`, `Pinch`, `Scroll`, `ScrollIntoView`.
- **Focus**: `Focus`, poi `Key("Return")`.
- **Menu e avvisi**: `ChooseMenu`, `ChoosePopup`; `Alerts()` elenca gli avvisi e `Answer` sceglie un'azione. Un avviso senza risposta riceve la sua azione di annullamento.
- **Finestre**: `Surfaces()` elenca finestre, pannelli e icone nella barra di sistema; `Surface("title:Settings")` agisce su una. `CloseWindow` e `RequestQuit` testano la chiusura.
- **Sistema**: `OpenLinks`, `ReceiveShare`, `DropFiles`, `DragFilesOut` e le richieste fatte dall'app, come `app.Shares`.
- **Controller di gioco**: `ConnectGamepad`, `SetGamepadButton` e `SetGamepadAxis`.
- **Dal lato dell'app**: `app.Post(fn)` esegue codice sulla goroutine dell'app.

Ogni passo attende che l'app si assesti e che le animazioni finiscano.

### Simulazioni

- `nsgotest.NewHTTPTransport` risponde alle richieste HTTP nel processo, senza finestra e sul web.
- `nsgotest.Storage` parte con dati salvati; `nsgotest.Environment` imposta piattaforma, aspetto, idioma e altro; `nsgotest.Locale` e `nsgotest.Idiom` impostano una cosa sola.
- Le esecuzioni senza finestra usano l'idioma telefono; passa `nsgotest.Idiom(core.IdiomDesktop)` per i layout desktop.

## Tempo

L'app gira su un orologio di test che parte dal 2026-01-01 e avanza solo quando il test lo fa avanzare. `app.Advance(d)` esegue i timer alla scadenza. `app.FastForward(d)` salta in avanti.

- Misura il tempo nell'app con `cx.Now()` e `cx.WallTime()`, non `time.Now()`, così i test possono spostarlo.
- Attendi il lavoro di altre goroutine con `app.WaitFor`, `WaitForGone` o `WaitUntil`; i loro timeout sono in tempo reale.
- `nsgotest.WallTime(t0)` imposta la data di oggi, per le schermate che ne dipendono.
- `nsgotest.ManualFrames()` ferma le animazioni per ispezionarle a metà con `Advance`.

## Eseguire i test

```sh
nsgo test
```

- `-run` sceglie i test; `-failfast` si ferma al primo fallimento.
- `-junit report.xml` scrive un rapporto; `-trace` stampa gli aggiornamenti di ogni passo.
- `-bench` esegue i benchmark; `-json` passa l'output di `go test`.
- `nsgo test . ./cmd/...` accetta pattern di package; senza, testa tutto ciò che sta sotto.
- Le opzioni dopo `--` vanno a `go test`: `nsgo test ./pkg -- -count=3`.
- `-timeout 20m` prima del percorso imposta il limite di tempo di Go per pacchetto; `-timeout 0` lo disabilita. Se omesso, si applica il valore predefinito di Go. Un successivo `-- -timeout=30m` ha la precedenza.
- Fuzzing con `nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`.

Tocca segnali e scope solo dalla goroutine dell'app; dai worker usa `cx.Post`. I test intercettano le violazioni.

## Eseguire su una piattaforma

Gli stessi test girano in una finestra reale, con l'input della piattaforma:

```sh
nsgo test -target macos
```

Target: `macos`, `windows`, `linux`, `web`, `ios`, `ios_simulator`, `tvos_simulator`, `watchos_simulator`, `android` o `all`.

- `app.Screenshot("en/library")` salva un PNG in `.nsgo/test/screenshots/<target>/`. `app.Capture()` restituisce l'immagine.
- Le finestre di test non rubano il focus all'app in cui lavori. `-activate` lo permette, quando un test ne ha bisogno.
- Sui telefoni, i test si installano accanto alla tua app e vengono rimossi dopo.
- `-timeout` imposta la scadenza di ogni test, tre minuti per impostazione predefinita.
- `-env KEY=VALUE` passa una variabile ai test, anche su un telefono.
- `nsgotest.Measure()` gira sull'orologio reale, per misurare la velocità; `app.Mark` etichetta le misure e `nsgotest.ProcessMemory()` legge la memoria.
- Dentro una vista web, `page.SendInput(core.WebClick(...))` invia clic e tasti reali; `Env.CanSendWebInput` dice cosa supporta la piattaforma.

Metti le opzioni di NSGo prima della cartella: `nsgo test -target web ./app`.

## Disegni senza finestra

`nsgotest.Render` trasforma il disegno registrato di un canvas in un'immagine, senza finestra, per confrontare i pixel:

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` usa le metriche di testo reali del sistema su desktop.
- `GPUReadPixels` legge i pixel di una vista GPU; la GPU software è esatta su un'architettura, quindi ammetti una piccola tolleranza tra macchine.
- `nsgotest.NoGPU()` testa il ripiego senza GPU.
- `nsgotest.TranslateShader` verifica che uno shader compili per ogni backend.

## Widget e Live Activity

`nsgotest.Widgets(true)` registra ciò che l'app pubblica; `app.Widgets()` legge le timeline. `nsgotest.LiveActivities(true)` registra le Live Activity; `app.LiveActivities()` le legge. Passare `false` testa il caso non disponibile.

## Rapporti sui media

`app.Play(selector, core.VideoInfo{Duration: time.Second})` segnala un video caricato. `app.NowPlaying()` legge ciò che l'app ha pubblicato nei controlli multimediali del sistema, e `app.MediaCommand` le invia un comando.

## Test TSX

I file `*.test.tsx` di un'app NSGo TSX girano con i suoi test Go; vedi [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
