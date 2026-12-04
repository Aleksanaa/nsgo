---
title: Tastiera e puntatore
description: Scorciatoie da tastiera e la loro registrazione, lettura dei tasti, pulsanti del mouse e blocco del puntatore.
group: Funzionalità di piattaforma
order: 66
---

## Scorciatoie

Un ruolo di modifica nel menu dell'applicazione si rivolge all'editor con il focus prima del suo fallback `OnSelect`. Su macOS, Annulla e Ripeti seguono la cronologia di quell'editor, e Taglia segue la sua selezione, anche mentre l'app è inattiva; senza un editor, il fallback resta abilitato.

Su iOS, passa a `cx.OnKeyWith` una funzione `core.KeyOptions.Title` per offrire la scorciatoia nel menu della tastiera del sistema finché il binding può attivarsi. `Group` dà il nome al suo menu su iPadOS 26 e versioni successive. Le funzioni possono leggere il catalogo dell'app, così i titoli delle scorciatoie seguono la lingua. Usa `app.KeyCommands()` nei test per esaminare l'elenco corrente.

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

Un registratore di scorciatoie permette all'utente di scegliere un tasto del genere. L'`OnKeyDown` di una vista `Focusable` sente ogni tasto premuto mentre ha il focus, prima dei binding dell'app, con i modificatori tenuti premuti, incluso un modificatore premuto da solo; restituire `true` sottrae il tasto ai binding, così registrare Comando+S non salva. `KeyEvent.Shortcut` scrive la pressione nel formato accettato da `OnKey` e `RegisterHotKey`, ogni modificatore per nome ("ctrl+shift+k", "alt+space", "shift+meta+k" per Comando+Maiusc+K), e "" per un modificatore da solo. Il suo `OnKeyUp` sente il rilascio di ciascuno di quei tasti, anche dopo che `OnKeyDown` lo ha consumato o il focus si è spostato, con i modificatori ancora premuti. Entrambi funzionano su macOS, Windows, Linux, il web, dove il browser mantiene le scorciatoie che non concede a nessuna pagina, Apple TV e in `nsgotest`; Android consegna gli eventi della tastiera fisica alle viste con il focus in modo asincrono, quindi il valore restituito dal loro `OnKeyDown` non può consumare il tasto. iPhone e iPad supportano l'interrogazione periodica dei tasti fisici. Una scorciatoia che l'app ha registrato a livello globale prende il suo tasto prima della vista, quindi un registratore la annulla mentre registra.

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

## Tasti e pulsanti del mouse

Un gioco o un canvas interroga invece i tasti. `core.KeysDown(cx)` elenca i tasti tenuti premuti sulla finestra e `core.KeyHeld(cx, "left")` indica se uno lo è: letture tracciate, che legge anche un ciclo `RequestAnimationFrame`. La prima lettura fa sì che la piattaforma riporti ogni tasto da quel momento in poi, quindi un tasto già premuto resta sconosciuto finché non viene premuto di nuovo; i tasti digitati in un campo o in una web view, o mentre un metodo di input compone, non risultano mai premuti, e un tasto ancora premuto quando la finestra perde il focus viene rilasciato in quel momento. Funzionano dove funziona `OnKeyUp` e su iPhone e iPad con una tastiera fisica.

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

Per un controllo legato a una posizione fisica, leggi `KeyEvent.Code`, `core.KeyCodesDown(cx)` o `core.KeyCodeHeld(cx, "KeyW")`. Il codice usa i nomi di `KeyboardEvent.code`: su AZERTY la posizione W di QWERTY ha `Code: "KeyW"` e `Key: "z"`. `core.KeyCodeLabel(cx, "KeyW")` fornisce l'etichetta di visualizzazione del layout attivo per un messaggio. Su iOS, Android, HarmonyOS e nei browser senza una mappa del layout, usa l'ultimo nome di tasto riportato in quella posizione e restituisce una stringa vuota finché non vede un tasto. HarmonyOS nomina sia la posizione sia il tasto a partire dal `KeyCode` di InputKit, poiché ArkUI non riporta alcuno scan code, quindi lì il nome del tasto non segue ancora un layout diverso da QWERTY.

Per i pulsanti del mouse, `View.OnMouseDown` e `View.OnMouseUp` consegnano un `core.MouseButtonEvent` per ogni pulsante (`core.MouseButtonLeft`, `core.MouseButtonRight`, `core.MouseButtonMiddle`, `core.MouseButtonBack`, `core.MouseButtonForward`) su macOS, Windows, Linux, il web e `nsgotest`, senza rendere la vista una tappa del focus della tastiera. `core.MouseButtonsDown(cx)` e `core.MouseButtonHeld(cx, core.MouseButtonRight)` sono letture tracciate dei pulsanti tenuti premuti sulla finestra, che si azzerano automaticamente quando la finestra perde il focus.

## Blocco del puntatore

In una telecamera di gioco o in un trascinamento che deve continuare al bordo dello schermo, chiama `ref.LockPointer()` da una pressione sulla vista che detiene il ref. Il puntatore resta fermo ed è nascosto mentre la vista riceve il movimento relativo in `OnPointerDelta(dx, dy)`. I valori positivi spostano verso destra e verso il basso.

Chiama la funzione restituita per rilasciare il blocco. Lo rilasciano anche Esc, la perdita del focus da parte della finestra, oppure nascondere o rimuovere la vista. Controlla `cx.Env().CanLockPointer()` per sapere se la superficie lo supporta. Il web richiede un gesto dell'utente come una pressione. Linux su Wayland richiede un compositor che supporti i vincoli del puntatore e il movimento relativo.
