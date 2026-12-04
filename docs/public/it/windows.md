---
title: Finestre e pannelli
description: Dimensionare, posizionare e sovrapporre le finestre desktop, aprire pannelli e icone nell’area di notifica, registrare scorciatoie globali e leggere puntatore, schermi e schermo intero.
group: Funzionalità di piattaforma
order: 65
---

## Dimensione e posizione

`desktop.SetWindowConstraints` limita le dimensioni del contenuto e controlla il ridimensionamento, la riduzione a icona e la massimizzazione; imposta `WindowOptions.Constraints` quando apri una finestra o usa `nsgo.WindowConstraints` per la finestra principale. Linux applica i massimi non fissi su X11 e rimuove i pulsanti di riduzione a icona e massimizzazione vietati dalla barra del titolo nativa di GTK su X11 e Wayland. Wayland supporta attualmente le dimensioni fisse solo come limite superiore.

I ridimensionamenti sul desktop su macOS, Windows e Linux attendono fino a 16 ms il nuovo layout prima di disegnare. Mantieni rapidi i calcoli reattivi e gli handler degli eventi così che il layout possa rispettare quella scadenza; esegui l'I/O lento su una goroutine e invia i risultati tramite `cx.Post`. Un'app occupata continua a ridimensionarsi e mostra il suo layout quando si rimette in pari.

`desktop.SetWindowFrame` sposta una finestra quando `WindowFrame.Move` è true, usando `X` e `Y` in punti dall'angolo superiore sinistro dello schermo principale. Le dimensioni non impostate mantengono i valori attuali. Controlla `desktop.CanPlaceWindows`: macOS, Windows e Linux su X11 supportano il posizionamento; una normale finestra toplevel di Wayland mantiene la posizione decisa dal compositor. `desktop.Frame` segue la posizione della finestra nativa su questi desktop.

Su macOS e Windows, `WindowFrame{Animated: true}` porta con un'animazione morbida un pannello visibile al suo nuovo frame, incluse le dimensioni di un pannello agganciato. I pannelli nascosti e il movimento ridotto applicano subito il nuovo frame. Le normali finestre macOS usano l'animazione di AppKit.

`desktop.SetWindowLevel` fa fluttuare una finestra sopra le altre, e `desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` o `WindowOptions.Workspaces` la mantiene su ogni spazio di lavoro, come un animaletto da scrivania, un HUD o un timer: su macOS su ogni Spazio e sopra gli spazi a schermo intero delle altre app, fuori da Cmd-`, e su Linux su ogni desktop virtuale di un window manager X11. Windows e Wayland la lasciano su quello in cui è stata aperta, e `desktop.CanSetWindowWorkspaces` indica se ha effetto: true su macOS e con un window manager X11 che supporta `_NET_WM_DESKTOP`. Una finestra principale va su ogni spazio di lavoro chiamando `desktop.SetWindowWorkspaces` dal suo contenuto. Nei test, `nsgotest.App.Window` elenca le richieste, e `nsgotest.Environment` imposta `CanSetWindowWorkspaces`.

Imposta `desktop.WindowOptions.Parent` su una finestra aperta dell'app per chiudere entrambe quando si chiude la finestra genitore. Sui desktop la finestra figlia resta sopra la genitore e la segue quando viene nascosta o ridotta a icona; una finestra figlia nascosta esplicitamente resta nascosta quando la genitore ritorna. Su macOS si centra anche sopra la genitore quando `Frame` non è impostato e la segue a schermo intero.

`WindowOptions.NoShadow` e `desktop.SetWindowShadow(cx, false)` tolgono l'ombra anche a una finestra Windows con la barra del titolo nascosta, che disegna la propria cornice; una finestra con la barra del titolo di sistema mantiene la sua cornice e la sua ombra, come una finestra Linux decorata dal suo window manager, dove `NoShadow` toglie solo l'ombra delle decorazioni proprie di GTK.

## Barre del titolo

Con `desktop.TitleBarHidden`, Windows e Linux offrono il menu dell'applicazione come popup quando si preme e si rilascia Alt da solo o F10. Alt con la prima lettera o cifra dell'etichetta di primo livello apre quel sottomenu o sceglie quel comando, nella scrittura dell'etichetta. I binding dell'app mantengono i loro tasti; Maiusc+F10 resta il tasto del menu contestuale, e gli altri accordi con Alt restano al sistema. Esc chiude il popup e ripristina il focus della tastiera.

## Finestre che lasciano passare il puntatore

`desktop.SetWindowPointerEvents` lascia passare il puntatore attraverso una finestra verso le finestre sottostanti, di qualsiasi app: `WindowPointerNone` ovunque, come fa un heads-up display, e `WindowPointerPainted` ovunque nessuna vista disegni qualcosa o ascolti il puntatore, come attorno a un animaletto da scrivania che riceve comunque pressioni, trascinamenti e clic destri su sé stesso; la barra del titolo disegnata dal sistema conta come nulla di disegnato. `WindowOptions.PointerEvents` e `PanelOptions.PointerEvents` aprono una finestra in questo modo. Una regione `Desktop.WindowDrag` continua a trascinare all'interno di un antenato premibile; un controllo premibile o di modifica più vicino mantiene il proprio input invece di trascinare la finestra. Una finestra che non riceve il puntatore non sente pressioni, quindi l'app lo restituisce tramite una scorciatoia, un'icona nella barra di sistema o un'altra finestra. Il codice controllato da un `Access` ha bisogno di `core.AccessOverlay`.

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

Su macOS e Windows, un'immagine in una finestra in modalità painted può impostare `Image.HitTestAlpha` a un valore maggiore di 0 e al massimo 1. Per esempio, 0.5 riceve il puntatore sui pixel dell'immagine opachi almeno per metà. La soglia si applica anche all'`OnPress` dell'immagine. Uno sfondo o un bordo della vista contano comunque come disegnati. Zero usa l'intera vista dell'immagine, così come le immagini su Linux.

In una finestra macOS in modalità painted, `Video.HitTestAlpha` applica la stessa soglia ai frame video decodificati. Funziona con `Controls` disattivato e una traccia video non trasformata, come HEVC con alfa per un animaletto da scrivania. Zero, un frame non disponibile e gli altri host desktop usano i limiti della vista video.

## Pannelli

`desktop.OpenPanel` apre un pannello come quelli che mostrano una scorciatoia del genere o un'icona nella barra di sistema: una finestra senza bordi sopra le altre. Come `desktop.OpenWindow`, `desktop.NewTray`, `mobile.OpenOverlay`, `audio.NewPlayer`, `audio.LoadSound` e `core.NewHolder`, appartiene direttamente al `cx` che passi anziché al proprietario dell'handler in esecuzione, quindi passare lo scope dell'app dall'`OnPress` di un pulsante mantiene viva la finestra, il pannello o il player dopo che lo scope di quel pulsante scompare; le primitive reattive (`Effect`, `Cleanup`, `AfterFunc`, `OnKey`) appartengono invece al proprietario in esecuzione, che `cx.Run` cambia. Una scheda popup si disegna su un pannello con `Transparent`, che non ha sfondo, cornice né ombra propri, così si vedono solo gli angoli arrotondati e il `BoxShadow` della scheda, con spazio per l'ombra all'interno del pannello; `FitContent` dimensiona il pannello in base al contenuto, fino a `Width` e `Height`, prima che venga mostrato la prima volta e quando il contenuto cambia. `desktop.Transparent` indica se in questo momento il pannello non disegna nulla di proprio, come avviene per una finestra trasparente, mentre `desktop.CanMakeWindowsTransparent` indica solo se una finestra potrebbe esserlo: dove è false, come su Linux senza compositor, dai uno sfondo al contenuto.

Su macOS, un pannello senza `Transparent` usa angoli squadrati quando una delle due dimensioni è inferiore a 24 punti e ripristina gli angoli arrotondati alle dimensioni normali.

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock` mantiene un pannello centrato lungo il bordo utilizzabile di uno schermo durante `Show`, `Focus`, `Toggle` e il ridimensionamento del contenuto. Imposta `Edge` su `core.PlaceTop`, `PlaceBottom`, `PlaceLeft` o `PlaceRight`, `Display` su un ID di `Env.Displays` (vuoto per lo schermo principale), e `Margin` sulla distanza in punti da quel bordo. Un pannello agganciato non può usare `ShowAt` o `MoveTo`; `SetWindowFrame` ne cambia solo le dimensioni. Un'icona nella barra di sistema lo mostra nella sua posizione di aggancio anziché sotto l'icona.

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` riporta il supporto all'aggancio separatamente dal posizionamento arbitrario delle finestre. macOS, Windows e X11 lo supportano; Wayland richiede la libreria di runtime facoltativa `libgtk4-layer-shell.so.0` e un compositor che implementi `zwlr_layer_shell_v1`. NSGo carica quella libreria prima di GTK; un host incorporante che ha già caricato Wayland deve precaricare gtk4-layer-shell prima di avviare l'host. Una libreria, un protocollo o uno schermo selezionato mancanti lasciano il pannello nascosto e chiamano `OnPlacementError`. Un aggancio su Wayland usa il livello superiore senza riservare spazio di lavoro: `NoActivate` lascia la tastiera alla finestra corrente, mentre un pannello senza di esso prende il focus esclusivo della tastiera finché non viene nascosto. Le normali finestre Wayland mantengono il consueto posizionamento del compositor.

## Icone nell’area di notifica

`desktop.NewTray` può disegnare un'icona dinamica con `TrayOptions.View` su macOS, Windows e Linux. Windows adatta il rendering trasparente della vista alla dimensione delle icone dell'area di notifica, e Linux la disegna alle dimensioni delle icone degli host StatusNotifierItem come KDE Plasma e l'estensione AppIndicator di GNOME; entrambi la aggiornano quando la vista cambia o un'immagine finisce di caricarsi. Usa `TrayOptions.OnClick`, `Panel` e `Menu` per le sue azioni.

`desktop.NewTray` mostra `TrayOptions.Title` accanto alla sua immagine o vista disegnata su macOS. Per un popup personalizzato, leggi `tray.ClickBounds()` dentro `OnClick` o `Menu` e passa il rettangolo disponibile a `panel.ShowAt(bounds, core.PlaceBottom)`. Usa gli stessi punti dello schermo di `Env.Displays` e include il titolo. I limiti non sono disponibili prima del primo clic, dopo la rimozione, su Linux e quando la shell di Windows non riesce a fornirli. Ogni clic sostituisce i limiti precedenti, così un risultato non disponibile non riutilizza mai un vecchio rettangolo. Impostare `TrayOptions.Panel` mantiene invece il comportamento predefinito di apertura e chiusura al clic.

## Scorciatoie globali

`desktop.RegisterHotKey` associa una scorciatoia globale, che funziona qualunque app sia in primo piano, su macOS, su Linux e in un'app Windows eseguita con `nsgo.Run(App)`. Lo `State` del suo handle indica se il sistema l'ha accettata: `HotKeyPending` finché non risponde, poi `HotKeyRegistered`, `HotKeyTaken` quando un'altra registrazione occupa la combinazione, oppure `HotKeyUnsupported` per un tasto o una piattaforma senza scorciatoie globali, così un registratore di scorciatoie può chiedere un'altra combinazione. Su macOS una combinazione risulta occupata solo quando l'app la detiene già o un'altra app l'ha registrata in modo esclusivo. Su Wayland il compositor chiede all'utente di associare la scorciatoia: è registrata una volta che l'utente l'ha fatto, e occupata quando l'utente o il compositor la tralasciano. Nei test, `nsgotest.HotKeyTaken` e `nsgotest.HotKeyUnsupported` fanno rispondere così le combinazioni.

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## Il puntatore e il tempo di inattività

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` legge il puntatore anche fuori dalle finestre dell'app su macOS, Windows e X11. Prende un campione per chiamata. Il punto è nelle stesse coordinate dello schermo di `desktop.Monitors(cx)` e `Window.ShowAt`. Su Wayland e sugli altri target non supportati, o se allo scope manca `core.AccessCursorPoint`, `available` è false.

## Schermo intero

`desktop.SetFullScreen(cx, true, displayID)` riempie lo schermo indicato da `cx.Env().Displays()` su macOS, Windows e Linux. Ometti l'ID per usare lo schermo corrente della finestra. Un ID sconosciuto lascia la finestra dov'è. Ripetere la stessa richiesta non ha effetto. `desktop.SetFullScreen(cx, false)` esce dallo schermo intero e ripristina il frame precedente della finestra. Sul web, entra da un handler di pressione. Il browser sceglie lo schermo, e `cx.Env().FullScreen()` segue l'entrata e l'uscita, incluso Esc.

## Schermi

`cx.Env().Display()` restituisce il `core.DisplayInfo` corrente della finestra e aggiorna i binding quando la finestra si sposta su un altro schermo. `cx.Env().Displays()` elenca gli schermi riportati dalla piattaforma. `RefreshRate` e `MaxRefreshRate` sono in Hz, con zero per una frequenza non disponibile. iOS riporta il massimo del pannello. HarmonyOS riporta lo schermo della finestra, la sua frequenza corrente e la frequenza massima supportata. Il web riporta lo schermo corrente e contrassegna la misurazione basata sui callback dei frame con `RefreshRateEstimated`. Nei test, imposta `Displays` e `DisplayID` tramite `nsgotest.Environment`.
