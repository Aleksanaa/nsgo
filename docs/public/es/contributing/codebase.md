---
title: El código
description: Dónde vive cada parte de NSGo y los documentos que explican por qué.
group: Contribuir
order: 111
---

NSGo es un solo módulo Go. Las apps importan sus paquetes desde arriba; el backend de cada plataforma está abajo y convierte los cambios en vistas nativas.

## Paquetes

| Paquete | Qué contiene |
| --- | --- |
| `nsgo` (la raíz) | `nsgo.Run` y `nsgo.NewView` |
| `core` | La API de la app: elementos, estilos, señales y servicios; diseño y texto |
| `base` | Componentes sin estilo |
| `ui` | Los componentes de `base` con aspecto |
| `mobile`, `desktop` | Lo que solo tienen los teléfonos o los escritorios |
| `nsgotest` | Pruebas que actúan como un usuario |
| `internal/engine`, `internal/driver`, `internal/layout` | El motor, el protocolo de montaje y el diseño |
| `internal/platform/<target>` | El backend de un objetivo |
| `cmd/nsgo` | La herramienta `nsgo` |
| `examples/` | La galería y otras apps |

Los paquetes solo importan hacia abajo; `internal/moduletest/layering_test.go` lo comprueba.

## Documentos de diseño

[ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md) describe los paquetes, los hilos y el flujo de datos, y lista los temas de `docs/architecture/`. Lee primero el tema de lo que cambias.

[AGENTS.md](https://github.com/nsgo-dev/nsgo/blob/main/AGENTS.md) recoge las reglas que sigue cada cambio. Las principales:

- Cada API tiene un solo hogar: `core`, `base`, `ui`, `mobile` o `desktop`.
- `base` no tiene aspecto; un componente `ui` es su forma `base` con aspecto.
- En `core` y `base` nada cambia por dispositivo por sí solo.
- Vistas nativas, iguales en todas las plataformas: lo que una tiene, las demás lo imitan.
- Nada de C escrito a mano, y solo macOS, Xcode y Go para compilar.

Lo que falta está en la [hoja de ruta](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).
