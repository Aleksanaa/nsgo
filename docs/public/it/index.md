---
title: Introduzione
description: Cos'è NSGo, dove gira e da dove iniziare.
order: 1
---

NSGo è un framework di interfaccia nativa multipiattaforma scritto in Go. Scrivi un'app una volta, in Go, e ogni piattaforma la disegna con le proprie viste.

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

Un'app è un package main Go. I componenti restituiscono elementi, come viste, testo e i controlli di `ui`. Lo stato vive nei segnali, e quando un segnale cambia si aggiorna solo ciò che lo legge. La stessa app si può scrivere anche in TSX con classi Tailwind, con [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).

## Dove gira

| Piattaforma | Disegna con |
| --- | --- |
| iOS e App Clip | UIKit e Core Text |
| tvOS | UIKit, guidato dal focus del telecomando |
| watchOS | SwiftUI e Core Graphics |
| Android | Le viste di Android |
| macOS | AppKit e Core Text |
| Windows | Direct2D e DirectWrite |
| Linux | GTK 4, Pango e Cairo |
| Web | Elementi DOM, da WebAssembly |
| HarmonyOS, sperimentale | ArkUI |
| [Miniprogrammi](building/mini-programs.md), sperimentale | Le viste di WeChat, QQ, Alipay e Douyin |
| [Minigiochi](building/mini-games.md), sperimentale | Un canvas su cui Go dipinge le sue viste |

Ogni target si compila su un Mac con Go; quelli Apple richiedono anche Xcode. Lo strumento `nsgo` crea, esegue, testa e impacchetta le app. Sui miniprogrammi, `nsgo build` suddivide automaticamente i grandi moduli WebAssembly in sottopacchetti per rispettare il limite di 2 MB del pacchetto principale.

Per i giochi 2D e 3D, [NSGo Game](https://nsgo.dev/game/) crea giochi multipiattaforma in Go per macOS, iOS, Windows, Linux, Android, web e i [minigiochi](building/mini-games.md) di WeChat e Douyin.

Un motore Go possiede l'app: il suo stato, gli stili, il layout e il testo. Ogni aggiornamento produce un gruppo di modifiche, che un backend sottile applica alle viste della piattaforma.

## Stato

I prossimi sviluppi sono nella [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md). NSGo porta in Go il design di [Native Shell](https://github.com/longbridge/nsh).

## Da dove iniziare

Leggi in quest'ordine; ogni passo richiede solo i precedenti.

1. **[Installazione](getting-started.md)**: installa `nsgo`, crea un'app ed eseguila.
2. **[Un'app di attività](tutorials/todo.md)**: stato, una lista e un test, in circa dieci minuti. Poi [un'app di note](tutorials/notes.md) e [una lista caricata dalla rete](tutorials/repos.md).
3. **Concetti chiave**: prima [componenti e stato](components.md), [layout](layout.md) e [stili](styles.md), poi il resto quando serve.
4. **[Componenti](ui.md)**: i controlli di `ui`, con demo dal vivo. `base` contiene gli stessi controlli senza aspetto, per chi scrive componenti.
5. **[Esecuzione e debug](debugging.md)** e **[test](testing.md)**.
6. **Funzionalità di piattaforma**, come [file](files.md), [rete](networking.md) e [notifiche](notifications.md), quando servono alla tua app.
7. **[Compilazione e rilascio](building/index.md)**: pacchetti, firma, store e web.

Scrivere componenti per le app di altri è in [Scrivere componenti](authoring/index.md), e lavorare su NSGo stesso in [Contribuire](contributing.md). La [demo dal vivo](https://nsgo.dev/gallery/) mostra ogni componente nel browser.

Negli esempi di codice, `cx` è lo `*core.Scope` che riceve un componente, e un blocco è un frammento di componente salvo diversa indicazione della pagina.
