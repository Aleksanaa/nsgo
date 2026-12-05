---
title: Palavras, testes e publicação
description: Traduza o que um componente diz, teste-o como um usuário faria e ofereça-o a outros apps.
group: Escrevendo componentes
order: 104
---

## Palavras

Um componente diz suas palavras, como rótulos para leitores de tela, pelos catálogos do seu pacote, nunca com literais de string:

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` escreve uma função por mensagem: `locales.Clear(cx)` a diz no idioma do app. Faça commit de `catalog_gen.go`, para os apps compilarem só com Go, e adicione um arquivo por idioma traduzido. Os apps podem fornecer outros idiomas ([As palavras do NSGo](../localization.md#as-palavras-do-nsgo)).

## Testes

Monte o componente em uma raiz pequena e use-o por papel e texto:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

`nsgo test` na raiz da biblioteca testa cada pacote; `-target macos` faz o mesmo em uma janela. Teste as duas aparências e `-lang en-XA` para pegar cores e palavras fixadas no código.

## Publicação

Uma biblioteca é um módulo Go; os apps a adicionam com `nsgo add <module>`. Mantenha as formas sem estilo e estilizada em pacotes separados, para apps com aparência própria não importarem estilos.

Para listá-la no índice do NSGo, para o `nsgo add <name>` encontrá-la, abra um pull request que a adicione a [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml). Ela precisa de um release com tag, um caminho de módulo sem redirecionamentos, dependências que mantenham os apps em um NSGo publicado e uma licença SPDX. Um workflow semanal verifica cada entrada. As equipes podem ter seu próprio [registro](../libraries.md#registros-próprios).

### Manifesto do módulo

Um `nsgo-module.yaml` opcional ao lado do `go.mod` diz ao `nsgo add` e ao `nsgo check` o que os apps devem saber:

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`: os pacotes que os apps importam; o `nsgo add` mostra suas linhas de import.
- `targets`: onde a biblioteca funciona; o `nsgo check` avisa nos outros alvos.
- `notes`: texto simples que o `nsgo add` mostra, como obrigações de licença.
- `components`: pacotes que os apps podem [copiar](../copying-components.md).

### Componentes copiáveis

O `nsgo check` aplica a cada componente declarado as regras com que o `nsgo add` copia:

- **Arquivos**: Go na raiz e em `locales/`, catálogos, imagens, fontes, sons, licenças e um README. Sem assembly, C, WebAssembly nem módulos aninhados.
- **Limites**: 256 arquivos, 1 MiB cada, 4 MiB no total, texto UTF-8.
- **Go**: sem cgo, sem imports `internal` que uma cópia não alcançaria, e nenhum `//go:generate` além de `go tool nsgo i18n` em `locales/`.
- **Sinalizados**, que o `nsgo add -y` recusa: caracteres de controle invisíveis, identificadores não ASCII e imports de `unsafe`, `syscall`, `purego`, `os/exec` ou `plugin`.
