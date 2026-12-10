---
title: Documentazione e sito
description: Scrivi una pagina di questa documentazione, traducila, esegui il sito e tieni aggiornata la skill degli agenti.
group: Contribuire
order: 113
---

## Una pagina

Questa documentazione è il Markdown in `docs/public/`, leggibile così com'è su GitHub. La cartella di ogni lingua rispecchia `en/` percorso per percorso; una pagina che manca in una lingua mostra quella inglese con un avviso. Ogni pagina inizia con un front matter:

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group` è il gruppo della pagina nella barra laterale, nella lingua della pagina, e `order` la posiziona. I gruppi seguono il percorso del lettore: tutorial, concetti chiave, componenti, strumenti, funzionalità di piattaforma, compilazione e rilascio, poi scrivere componenti e contribuire. Una pagina senza gruppo, come l'introduzione, viene prima.
- Il layout mostra titolo e descrizione, quindi il corpo inizia da `##`.

Collega le pagine con link `.md` relativi (`[Test](testing.md#eseguire-su-una-piattaforma)`); il sito li trasforma nei suoi URL. Ogni pagina risponde a una domanda; il funzionamento interno di NSGo resta in `docs/architecture/`.

## Scrivere una pagina

I lettori cercano il compito che hanno davanti, quindi una pagina inizia da ciò che serve ai più e lascia il resto a dopo:

1. **Prima il caso comune.** Apri con il comando o il codice più breve che funziona, con una o due frasi di contesto; ciò che è sperimentale o obbligatorio lo dice qui.
2. **Un compito per sezione.** Dai a ogni `##` il nome di ciò che il lettore vuole fare ("Anteprima e caricamento"), con una frase su cosa fa, il suo codice e poi brevi punti elenco.
3. **Tabelle ed elenchi anziché prosa** per opzioni, piattaforme, limiti e cosa funziona dove. Un paragrafo contiene un'idea, in poche frasi.
4. **Breve e semplice.** Frasi brevi con parole di tutti i giorni; taglia ciò che al lettore non mancherebbe. Come decide lo strumento, i limiti di tempo e i casi limite rari restano in `docs/architecture/`, nei commenti del codice e nella skill.

Dividi una pagina che copre due cose che il lettore cerca separatamente, come miniprogrammi e minigiochi. Mantieni i titoli a cui puntano altre pagine, la skill o i README.

## Il sito

Il sorgente di nsgo.dev è in [nsgo-website](https://github.com/nsgo-dev/nsgo-website), la cui build legge `docs/public/`, `benchmark/results/`, `examples/gallery` e `examples/previews` da questo repository. Unire una modifica qui non la pubblica: un maintainer avvia a mano il [Website workflow](https://github.com/nsgo-dev/nsgo-website/actions/workflows/website.yml). Per eseguire il sito, con [Bun](https://bun.com) 1.4 o successivo:

```sh
git clone https://github.com/nsgo-dev/nsgo-website
cd nsgo-website/source
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

Imposta `NSGO_WEBSITE_REPOS` su una cartella che contiene il tuo checkout come `<folder>/nsgo-dev/nsgo` per vedere le tue modifiche invece di `main`. Il [README](https://github.com/nsgo-dev/nsgo-website#readme) del sito spiega come si costruisce e pubblica.

## Per gli agenti

Il sito pubblica anche le pagine inglesi per i modelli linguistici: `/llms.txt` le elenca, `/llms-full.txt` le contiene tutte e `/docs/<page>.md` ne contiene una, con link assoluti e senza i segni dei blocchi di codice ([`llms.ts`](https://github.com/nsgo-dev/nsgo-website/blob/main/source/src/lib/llms.ts)). Seguono le pagine senza un passo proprio.

`skills/nsgo/` è la skill che gli agenti installano con `bunx skills add nsgo-dev/nsgo`: `SKILL.md` con le regole che segue un'app, e `references/` lette quando un compito ne ha bisogno. Modificala nella stessa modifica della documentazione quando cambiano ciò che scrive un'app, i comandi dello strumento, i test o l'impacchettamento; limitala a ciò che un agente deve seguire e rimanda alla documentazione per il resto. `go tool nsgo test -run TestSkills .` verifica il suo front matter, i suoi link e ogni nome di NSGo che menziona.
