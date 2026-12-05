---
title: A base de código
description: Onde fica cada parte do NSGo, e os documentos que explicam o porquê.
group: Contribuir
order: 111
---

O NSGo é um único módulo Go. Os apps importam seus pacotes de cima; o backend de cada plataforma fica embaixo e transforma as mudanças em views nativas.

## Pacotes

| Pacote | O que contém |
| --- | --- |
| `nsgo` (a raiz) | `nsgo.Run` e `nsgo.NewView` |
| `core` | A API do app: elementos, estilos, sinais e serviços; layout e texto |
| `base` | Componentes sem estilo |
| `ui` | Os componentes de `base` com aparência |
| `mobile`, `desktop` | O que só celulares ou só desktops têm |
| `nsgotest` | Testes que agem como um usuário |
| `internal/engine`, `internal/driver`, `internal/layout` | O motor, o protocolo de montagem e o layout |
| `internal/platform/<target>` | O backend de um alvo |
| `cmd/nsgo` | A ferramenta `nsgo` |
| `examples/` | A galeria e outros apps |

Os pacotes só importam para baixo; `internal/moduletest/layering_test.go` verifica isso.

## Documentos de design

[ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md) mapeia os pacotes, threads e fluxo de dados, e lista os assuntos em `docs/architecture/`. Leia primeiro o assunto do que você muda.

[AGENTS.md](https://github.com/nsgo-dev/nsgo/blob/main/AGENTS.md) contém as regras que toda mudança segue. As principais:

- Cada API tem um só lugar: `core`, `base`, `ui`, `mobile` ou `desktop`.
- `base` não tem aparência; um componente `ui` é sua forma `base` com aparência.
- Nada muda sozinho por dispositivo em `core` ou `base`.
- Views nativas, iguais em todas as plataformas: o que uma tem, as outras imitam.
- Nada de C escrito à mão, e só macOS, Xcode e Go para compilar.

O que falta está no [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).
