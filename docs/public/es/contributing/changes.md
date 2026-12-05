---
title: Hacer un cambio
description: "Lo que necesita una pull request a NSGo: todos los backends, pruebas, documentación y una línea de changelog."
group: Contribuir
order: 112
---

## Antes de empezar

Abre una issue o discusión para cualquier cosa mayor que un arreglo, para acordar antes el diseño. Las preguntas abiertas se deciden en [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions).

## Todos los backends

Un cambio en un backend suele corresponder también a los demás. Hazlo en todos los objetivos o anota la carencia en la [hoja de ruta](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).

## Comprobaciones

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

Añade una prueba de lo que cambias y ejecuta la [galería](../contributing.md#la-galería) en las plataformas que tocaste. Formatea con `gofmt`; la CI falla con archivos sin formatear.

## La pull request

1. Titúlala como un Conventional Commit, como `fix(linux): keep the caret after a paste`; se convierte en el commit squash.
2. Rellena la plantilla: objetivos tocados, capturas de antes y después, comprobaciones ejecutadas.
3. Rellena el bloque `Local CI`: el commit que subiste, su base de `main`, cada comando con su código de salida como `→ N`, el resultado y lo que una ejecución local no cubre.

Un bot etiqueta la pull request como `local-ci-pass`, `local-ci-fail` o `local-ci-skipped` según ese bloque. Las comprobaciones obligatorias deciden igualmente la fusión.

## Documentación y changelog

- Actualiza el documento cuyos hechos cambian: `docs/architecture/` para cómo funciona NSGo, `docs/public/` para cómo lo usan las apps ([Documentación y sitio web](docs.md)).
- Mantén equivalentes `README.md` y `docs/readme/README.zh-CN.md`.
- Anota lo que los usuarios pueden ver en una línea, como `(#12 by @you)`, en un archivo propio en `changelog.d/` bajo su encabezado, como `### Fixed` ([formato](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)).
- Pon bajo `### Breaking` los cambios que obligan a las apps a editar su código, diciendo cómo actualizar.
