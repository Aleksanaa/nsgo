---
title: Bibliotecas
description: Adicione e remova bibliotecas Go com nsgo add e nsgo remove.
group: Ferramentas
order: 57
---

## Adicionar bibliotecas

`nsgo add` é um `go get` que mostra seu plano primeiro:

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

O plano mostra a versão, o dono e as licenças de cada módulo, suas bibliotecas nativas e as linhas que o `go.mod` e o `go.sum` receberiam:

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- Ele pergunta antes de escrever; `-y` aplica sem perguntar.
- Nomes curtos, como `media`, vêm do índice embutido do NSGo.
- Ele recusa uma biblioteca cuja licença viola a política `licenses` do app, uma que exige um Go mais novo, e tirar o NSGo das versões publicadas.
- Não escreve nada se for interrompido.

### Registros próprios

Nomeie as bibliotecas da sua equipe no `nsgo.yaml`:

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # resolve chart in @acme; bare names never check custom registries
nsgo add @acme/chart@v1.3.0          # pin a specific version
nsgo add -list                       # list NSGo's index and every configured registry's items (with their @prefix)
nsgo add -list @acme charts          # filter one registry by words across name, description and tags
```

Um registro é um arquivo YAML de `items`, cada um com `name`, `module`, `description` e `license`. Os remotos ficam em cache para uso offline.

## Remover bibliotecas

Quando nada mais importa uma biblioteca, remova-a:

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

Ele pré-visualiza o `go mod tidy` e recusa enquanto algum pacote ainda importa a biblioteca.

## Bibliotecas de pacotes Go

Apps compilam sem cgo. Uma biblioteca que precisa de uma biblioteca nativa a entrega pré-compilada via `nsgo-natives.yaml`, e o NSGo a copia, assina e empacota sem nenhum passo para o autor do app ([Bibliotecas nativas](native-libraries.md)).
