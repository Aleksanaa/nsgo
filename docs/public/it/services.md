---
title: Servizi di piattaforma
description: Avvisi, appunti, apertura di link e file, icone dei menu, ciclo di vita dell’app, batteria, orientamento e gesti di sistema.
group: Funzionalità di piattaforma
order: 64
---

## Avvisi e appunti

`cx.ShowAlert` mostra l'avviso o l'action sheet della piattaforma. Le sue `Actions` vengono restituite per indice, e un ruolo disegna i pulsanti di annullamento e distruttivi secondo le convenzioni della piattaforma. Su macOS, avvisi e selettori di file usano un foglio (sheet) finché la loro finestra è visibile. Una finestra nascosta, ridotta a icona o fuori schermo, oppure un'app nella barra di sistema senza finestra, apre invece la finestra di dialogo separatamente. Chiudere la finestra richiedente annulla le sue finestre di dialogo.

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

`SetClipboard` scrive testo e `SetClipboardImage` un'immagine. `ReadClipboard`, `ReadClipboardImage` e `ReadClipboardFiles` rispondono in modo asincrono, e `HasClipboardText` e `HasClipboardImage` leggono cosa contengono gli appunti senza mostrare un avviso di incolla. `core.FileFromURL` apre come `core.File` gli URL forniti da `ReadClipboardFiles` e `View.OnFileDrop`: URL `file:` e, sul web, URL `blob:`.

tvOS non ha appunti pubblici. Le scritture negli appunti vengono ignorate, le letture non restituiscono contenuto e i controlli di presenza restituiscono false.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

Su macOS e Windows, `ReadClipboardItems` fornisce un'istantanea di tutte le rappresentazioni in byte disponibili, fino a 48 MiB. Ogni elemento porta valori `ClipboardRepresentation` ordinati con un `Type` nativo e i suoi `Data` grezzi, inclusi i formati di sola presenza con dati vuoti. `ClipboardFormats` elenca i nomi dei formati nativi senza copiarne il contenuto. Per ripristinare un'istantanea, passala a `WriteClipboardItems` insieme a un callback facoltativo che riceve l'errore di scrittura. Una slice vuota svuota gli appunti. Confronta per uguaglianza i valori di `ClipboardChangeCount` per rilevare una nuova copia, anche quando il testo copiato è identico.

macOS conserva i confini degli elementi e i nomi dei tipi del pasteboard. Windows usa un solo elemento e preserva i nomi Win32 basati su byte come `CF_HDROP` e i formati registrati come `Rich Text Format`. In scrittura combina gli elementi con formati distinti e usa un byte zero per un contenuto vuoto. Handle GDI, formati owner-display e ID numerici di formati privati vengono omessi. Sulle altre piattaforme, i callback di lettura e scrittura ricevono `CodeUnavailable` e il callback del conteggio riceve `-1`.

## Aprire link e file

`cx.OpenURL` apre un URL nel browser o nell'app del sistema, e `core.CheckURL` indica cosa rifiuta: nessuno schema, oltre 16 KiB, spazi, un indirizzo web senza host, e `javascript:`, `data:`, `blob:`, `file:`, `about:` e `asset:`.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` apre un file dell'app nell'app associata al suo tipo, e `cx.Share` mostra il foglio di condivisione del sistema per file, testo o entrambi su macOS, iOS, Android, Windows, Linux (tramite il portale desktop o il file manager) e il web (`navigator.share`). Un `core.SharedFile` è un percorso su disco — oppure, per `Share` sul web e ovunque un file sia tenuto in memoria, i suoi byte `Data` — con il nome e il tipo che vede l'altra app. Sui desktop, `desktop.RevealFile` mostra un file o una cartella selezionati nel Finder, in Esplora file o nel file manager, e `desktop.TrashFile` lo sposta nel Cestino; non elimina mai in modo permanente, e risponde `core.ErrNoTrash` lasciando l'elemento al suo posto quando il volume non ha un cestino o il cestino non lo conserverebbe, come un file più grande del Cestino di Windows.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` riceve testo e file per [`android.share_types`](building/integration.md#condivisioni-in-ingresso-su-android) o [`apple.share_types`](building/integration.md#condivisioni-in-ingresso-su-ios). Le condivisioni Android possono avviare l'app; iOS le mette in coda in un App Group finché l'app non è attiva o l'utente non la apre la volta successiva. Le condivisioni in sospeso attendono il primo handler. iOS conserva il lotto della casella in arrivo finché il callback non ritorna; la consegna avviene almeno una volta anche attraverso l'uscita del processo. Il testo arriva in `Text`, e i file arrivano come copie leggibili nella cache con `Path`, `Name` e `MIME`. Sposta o copia un file in un archivio persistente se deve sopravvivere alla cache.

`desktop.LookUp` mostra il pannello del dizionario di sistema per un testo, come fa un tocco con tre dita su macOS, disegnato sopra un riquadro in una vista: il testo e il riquadro di una selezione con il `Ref` della sua vista `Selectable`. `desktop.CanLookUp` indica se è possibile, in una finestra su macOS; Windows, Linux e il web non hanno un pannello del genere. Nei test, `nsgotest.App.LookUps` elenca i pannelli mostrati quando `nsgotest.Environment` imposta `CanLookUp`.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` richiede le anteprime dei file, a partire da un indice, e aggiorna i file quando viene richiamato mentre il pannello è aperto. `desktop.CanQuickLook` indica la disponibilità in una finestra propria dell'app su macOS e Windows, e su Linux quando la sessione espone il servizio D-Bus di GNOME Sushi in esecuzione o attivabile. Windows usa il gestore di anteprima registrato per il tipo di file; i formati supportati dipendono dai gestori o dal visualizzatore installati. Un risultato true significa che la piattaforma è stata interpellata, non che abbia mostrato il file.

Spazio o Esc chiude il pannello. I tasti freccia selezionano i file della richiesta su Windows e nelle versioni di Sushi che riportano selezione e proprietà su X11. Su Wayland, Linux apre attualmente un'anteprima senza finestra genitore; la chiusura automatica con il proprietario e la selezione con le frecce non sono disponibili. I visualizzatori specifici di KDE e il web non sono supportati.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## Icone nei menu nativi

`desktop.MenuItem.Icon` mostra un'icona accanto a una voce nei menu dell'applicazione, del Dock, della barra di sistema e nei menu a comparsa su macOS, Windows e Linux. Un `desktop.MenuIcon` accetta un'icona vettoriale già analizzata (`SVG`, come `lucide.Folder()`), byte di immagine codificati (`Data`, PNG, JPEG, GIF, WebP o SVG) oppure una `core.ImageSource` locale, asset o in pixel (`Source`). Impostare `Template` colora un'immagine monocromatica con il colore del testo del menu, seguendo l'aspetto chiaro e scuro (e lo stato di evidenziazione su macOS); le icone `SVG` monocromatiche sono trattate come template per impostazione predefinita.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

Le icone vengono caricate in modo sincrono da sorgenti locali; URL remoti e immagini non valide lasciano la voce senza icona. Etichette dei menu, scorciatoie e indicatori di spunta e di opzione mantengono il loro comportamento nativo.

Nei test, `nsgotest.MenuItem.Icon` registra l'icona di ogni voce in `app.Menu`, `app.DockMenu` e `app.PopupMenu`.

## Ciclo di vita e dispositivo

`cx.Env().Lifecycle()` indica se l'app è attiva, inattiva o in background: sui desktop, la finestra in cui si trova `cx`, così il contenuto di una finestra ridotta a icona può andare in pausa mentre un'altra finestra è visibile, e nello scope proprio dell'app tutte le sue finestre insieme. `desktop.Minimized(cx)` indica se quella finestra è ridotta a icona, e `desktop.FrontmostApp(cx)` quale applicazione è in primo piano sul desktop, inclusa l'app stessa, e se la sua finestra è a schermo intero, come la segue un animaletto da scrivania o un time tracker; `desktop.CanReadFrontmostApp(cx)` indica se può essere seguita, su macOS, Windows, X11 e sui compositor Wayland supportati. `cx.OnQuit` fa pulizia quando l'app esce, in qualunque modo lo faccia, con 200 ms a disposizione per il suo lavoro. `desktop.OnQuitRequest` può annullare o rimandare una voce di menu Esci del desktop o `desktop.RequestQuit(cx)`. Su macOS, Windows e Linux viene eseguito anche dopo `OnClosing` quando chiudere una finestra terminerebbe l'app. `desktop.RequestRestart(cx)` interpella gli stessi handler prima di riavviare; `desktop.Restart(cx)` resta immediato. Anche i riavvii dell'updater su Linux e Windows chiedono, così un salvataggio può annullarli o rimandarli. Quando il sistema segnala logout, riavvio o spegnimento, `q.Forced()` è true e l'app prosegue attraverso `OnQuit`. Controlla `Forced()` prima di chiedere una decisione all'utente. `cx.SetAppearance` forza il tema chiaro o scuro, `cx.SetLocale` sceglie la lingua, `cx.OnKey` associa una scorciatoia da tastiera, che resta inattiva mentre ciò che mostra il suo proprietario è nascosto o sotto una finestra di dialogo a meno che `core.KeyOptions{OverModals: true}` non la mantenga, che prende il suo tasto prima del menu dell'applicazione a meno che `YieldsToMenu` non lo lasci a una voce di menu abilitata con la stessa scorciatoia nel punto in cui si trova il focus (mentre un campo di testo o una web view ha il focus, una voce `MenuNotEditing` lascia il tasto al binding e lo sottrae alle voci successive con la stessa scorciatoia, e il menu di Linux non prende nessun tasto premuto senza Control, Alt o un tasto logo, quindi lì il binding mantiene un tasto del genere), che funziona nella finestra in cui si trova `cx` a meno che `AllSurfaces` non la associ in ogni finestra e pannello dell'app, anche quelli aperti in seguito, per una scorciatoia valida in tutta l'app, che resta inattiva in tutti mentre ciò che mostra il suo proprietario è nascosto nella finestra in cui è associata, e che lascia a un controllo con il focus i tasti che usa, a un pulsante Invio e Spazio e a uno slider, una barra di schede o un gruppo di opzioni le frecce, a meno che non sia associata con `core.KeyAlways` o `core.KeyNotEditing`; `cx.OnOpenFiles` riceve i documenti aperti su macOS, Windows, Linux e iOS. iOS importa i file normali in un archivio temporaneo di proprietà dell'app; spostali in `cx.DataDir()` per conservarli. Su macOS, chiudere la finestra che forniva il menu dell'applicazione ripristina il menu della finestra superstite più recente, o quello predefinito quando non ne resta nessuna.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

Su Wayland, il rilevamento dell'app in primo piano richiede la versione 2 o successiva del protocollo wlr foreign-toplevel del compositor; gli altri compositor riportano `CanReadFrontmostApp` false. Il suo ID è l'ID applicazione Wayland, il nome proviene dalla voce desktop quando disponibile, e il PID è 0. Le app Windows pacchettizzate usano il loro AUMID al posto del percorso di un frame host. macOS segue lo stato di presentazione a schermo intero di AppKit invece di dedurlo dalle dimensioni della finestra.

`cx.Env().DeviceName()` è il nome che l'utente ha dato al dispositivo, e `cx.Env().DeviceModel()` il suo modello hardware, come `Mac15,7`, `iPhone15,2` o `Google Pixel 8`, così un'app può distinguere due dispositivi abbinati. macOS, Android, Windows e Linux forniscono entrambi; iOS fornisce il modello, e il nome solo a un'app con l'entitlement di Apple per il nome del dispositivo assegnato dall'utente. watchOS fornisce il suo identificatore hardware, HarmonyOS il nome commerciale o il modello del prodotto, e i mini programmi la marca e il modello della piattaforma; questi target lasciano vuoto il nome assegnato dall'utente. Il web non fornisce né l'uno né l'altro. I test li impostano con `nsgotest.Environment`.

`cx.Env().ThermalState()` riporta `core.ThermalNominal`, `ThermalFair`, `ThermalSerious` o `ThermalCritical` sulle piattaforme Apple e su Android API 29 o successive. `cx.Env().LowPowerMode()` riporta `core.LowPowerOn` o `LowPowerOff` sulle piattaforme Apple, su Android, su Windows e sulle sessioni Linux con power-profiles-daemon. Dove il sistema non fornisce un valore, le letture restituiscono `ThermalUnknown` e `LowPowerUnknown`. Ogni lettura segue le modifiche in modo indipendente, così un'app può adattare il proprio carico di lavoro durante l'esecuzione. Nei test imposta `ThermalState` e `LowPowerMode` su `core.Environment` tramite `nsgotest.Environment` o `app.SetEnvironment`.

## Mantenere lo schermo acceso

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` mantiene acceso lo schermo finché non viene eseguita la funzione di rilascio restituita o lo scope corrente non viene eliminato. Su Android il blocco si applica mentre l'app è visibile. Sul web funziona in un contesto sicuro con il supporto di Screen Wake Lock, e la pagina richiede di nuovo il blocco quando torna visibile. Safari può richiedere una pressione o un tasto prima di concedere la prima richiesta. I blocchi riservati al computer non hanno effetto su queste due piattaforme.

## Orientamento dell'interfaccia

Chiama `cx.RequestOrientation(core.OrientationLandscape)` nello scope di un player a schermo intero per chiedere a iOS, Android, HarmonyOS o al browser l'orientamento orizzontale. Ha effetto la richiesta più recente il cui scope è ancora attivo. Quando quello scope termina, riprende la richiesta precedente oppure l'app torna alla sua consueta politica di orientamento.

Su iOS 16 e versioni successive la richiesta può ruotare l'interfaccia immediatamente. Sulle versioni di iOS precedenti limita la successiva rotazione del sistema. Le `IOS.SupportedOrientations` di una finestra modale presentata hanno la precedenza. Su Android e HarmonyOS, una combinazione di direzioni verticali e orizzontali che il sistema non può rappresentare viene ridotta a una sola direzione consentita, preferendo quella già mostrata. Android può ignorare le richieste di orientamento nelle modalità a schermo grande o multi-finestra.

In un'app web, chiama `desktop.ToggleFullScreen(cx)` da un handler di pressione che apre lo scope del player. Il browser entra a schermo intero a partire dalla pressione, poi NSGo applica la richiesta di orientamento del player. Uscire dallo schermo intero rilascia il blocco. La console del browser riporta le operazioni non supportate e i rifiuti.

`nsgotest.App.Orientation` registra l'ultima maschera richiesta, con zero per la consueta politica di orientamento.

## Gesti di sistema dai bordi

Un gioco con controlli touch al bordo dello schermo può chiamare `mobile.DeferSystemGestures` mentre i controlli sono attivi. Usa la funzione restituita per rilasciare la richiesta in anticipo. La richiesta termina anche quando il suo scope viene ripulito. Le richieste di più scope nella stessa finestra si combinano.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS usa i bordi fisici dello schermo. Android 10 e versioni successive usano rettangoli in punti della superficie misurati dall'angolo superiore sinistro. Mantieni i rettangoli attorno ai controlli che ne hanno bisogno. Android si riserva il gesto Home e limita l'area che un'app può escludere dal gesto Indietro. `nsgotest.App.SystemGestures` fornisce ai test la richiesta combinata corrente sulla loro superficie principale. Usa `Surface.SystemGestures()` per un'altra finestra.

## Overlay su Android

`mobile.OpenOverlay` mostra una vista dell'app sopra le altre app su Android, un albero proprio che condivide i segnali dell'app, e un servizio in primo piano mantiene l'app in esecuzione mentre è visibile. L'app elenca `SYSTEM_ALERT_WINDOW` sotto `android.permissions`, e l'utente lo concede nelle impostazioni del sistema, che `mobile.RequestOverlayPermission` apre; senza di esso l'overlay termina subito e `OnEnd` ne riceve il motivo. Riceve i tocchi ma lascia i tasti e i tocchi attorno all'app in primo piano, a meno che non sia `Focusable` o `Passive`, e si sposta con `desktop.SetWindowFrame` dal suo contenuto. Le altre piattaforme non ne aprono nessuno.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## Prossimi passi

- [Notifiche](notifications.md): permesso, badge e pressioni.
- [Moduli](forms.md): campi di testo e tastiera.
- [Incorporamento](embedding.md): i servizi che un'app host fornisce alla sua app incorporata.
- [Compilazione e distribuzione](building/index.md): i permessi e i file di cui un package ha bisogno.
