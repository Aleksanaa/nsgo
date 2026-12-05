---
title: Copiar componentes
description: Copie componentes como chat e file-picker para o seu app com nsgo add, e mantenha-os atualizados.
group: Componentes
order: 53
---

Quando precisar mudar um componente em vez de configurá-lo, copie-o para o seu app. A cópia passa a ser seu próprio código Go.

## Copiar um

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

Os componentes copiáveis do NSGo são `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor` e `terminal`. Qualquer módulo pode declarar os seus em `nsgo-module.yaml`; copie-os com `nsgo add <module>#<component>`.

As cópias vão para `components/<package>` ao lado do `nsgo.yaml`. Mude a pasta no `nsgo.yaml`:

```yaml
components:
  dir: ui/components
```

`nsgo add` mostra seu plano antes de escrever. Ele verifica o download, recusa código arriscado, reescreve os imports para o caminho da cópia, gera suas traduções e adiciona ao `go.mod` o que ela precisa.

## Ver o que você mudou

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

Cada cópia contém um `nsgo-copy.yaml` que registra de onde ela veio, com o qual o `nsgo diff` compara.

## Atualizar uma cópia

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` mantém suas edições: arquivos que só o autor mudou são atualizados, arquivos que só você mudou ficam. Quando os dois mudaram um arquivo, ele para sem escrever; leve suas edições à mão:

1. `nsgo diff chat > chat.patch` salva suas edições.
2. Desfaça suas edições no arquivo em conflito.
3. `nsgo add chat@v0.5.0` pega a nova versão.
4. Aplique `chat.patch` de novo, depois execute `nsgo diff chat` e `nsgo check`.

## Quando o NSGo evolui

Uma cópia pode parar de compilar depois que o NSGo muda sua API. `nsgo add` avisa antes de uma atualização que quebraria uma cópia. `nsgo check` avisa quando a versão de uma cópia difere da exigida no `go.mod`, e nomeia a cópia quando ela não compila, com os comandos para atualizá-la.

## Licenças

Os arquivos de licença vão junto com a cópia, e `nsgo build` lista a cópia em `THIRD_PARTY_NOTICES.txt`. Para componentes Apache-2.0 como `chat`, marque os arquivos que você muda; `nsgo diff -stat` os lista.
