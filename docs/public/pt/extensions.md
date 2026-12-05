---
title: Extensões e plugins
description: Adicione comandos ao nsgo, entre em seus builds com plugins e execute o nsgo que um módulo fixa.
group: Ferramentas
order: 60
---

## Extensões

`nsgo X` executa uma extensão quando `X` não é um comando embutido, como o git e o cargo fazem:

1. Uma ferramenta chamada `X` ou `nsgo-X` no `go.mod` do módulo, na versão exigida.
2. Senão, um programa `nsgo-X` no `PATH`.

Uma biblioteca entrega uma como pacote main Go com o nome do comando. Apps a adicionam com `go get -tool example.com/maps/cmd/maps@latest` e depois executam `nsgo maps`. `nsgo help` lista as extensões encontradas.

## Plugins

Um plugin entra no `nsgo build`, `dev`, `check` e `test`: pode adicionar arquivos aos builds, recarregar seus próprios arquivos e adicionar verificações e testes. O [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) é um. Adicione-o ao módulo e ative-o no `nsgo.yaml`:

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` define uma configuração para uma execução. Escreva um plugin com o pacote `toolplugin`, cujo `Handle` responde às requisições JSON do `nsgo`.

## O nsgo do módulo

O `go.mod` fixa o NSGo do projeto. Dentro do projeto, um `nsgo` instalado de outra versão executa o fixado, para que todos compilem igual. `nsgo version` diz qual rodou. `NSGO_NO_DELEGATE=1` executa o instalado.
