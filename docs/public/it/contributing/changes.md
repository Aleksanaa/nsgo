---
title: Fare una modifica
description: "Cosa serve a una pull request per NSGo: ogni backend, test, documentazione e una riga di changelog."
group: Contribuire
order: 112
---

## Prima di iniziare

Apri una issue o una discussione per qualsiasi cosa più grande di una correzione, per accordarvi prima sul design. Le domande aperte si decidono in [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions).

## Ogni backend

Una modifica in un backend di solito vale anche per gli altri. Falla su ogni target, o annota la mancanza nella [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).

## Verifiche

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

Aggiungi un test per ciò che modifichi, ed esegui la [galleria](../contributing.md#la-galleria) sulle piattaforme toccate. Formatta con `gofmt`; la CI fallisce sui file non formattati.

## La pull request

1. Dalle un titolo da Conventional Commit, come `fix(linux): keep the caret after a paste`; diventa il commit di squash.
2. Compila il modello: target toccati, screenshot prima e dopo, verifiche eseguite.
3. Compila il blocco `Local CI`: il commit inviato, la sua base su `main`, ogni comando con il suo codice di uscita come `→ N`, il risultato e ciò che un'esecuzione locale non copre.

Un bot etichetta la pull request come `local-ci-pass`, `local-ci-fail` o `local-ci-skipped` in base a quel blocco. Le verifiche obbligatorie decidono comunque l'unione.

## Documentazione e changelog

- Aggiorna il documento i cui fatti cambiano: `docs/architecture/` per come funziona NSGo, `docs/public/` per come lo usano le app ([Documentazione e sito](docs.md)).
- Mantieni equivalenti `README.md` e `docs/readme/README.zh-CN.md`.
- Annota ciò che vedono gli utenti in una riga, come `(#12 by @you)`, in un file proprio in `changelog.d/` sotto il suo titolo, come `### Fixed` ([formato](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)).
- Metti sotto `### Breaking` le modifiche che costringono le app a cambiare il codice, dicendo come aggiornare.
