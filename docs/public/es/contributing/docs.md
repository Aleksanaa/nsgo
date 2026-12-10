---
title: Documentación y sitio web
description: Escribe una página de esta documentación, tradúcela, ejecuta el sitio web y mantén al día la skill de los agentes.
group: Contribuir
order: 113
---

## Una página

Esta documentación es el Markdown de `docs/public/`, legible tal cual en GitHub. La carpeta de cada idioma refleja `en/` ruta por ruta; una página que falta en un idioma muestra la inglesa con un aviso. Cada página empieza con front matter:

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group` es el grupo de la página en la barra lateral, en el idioma de la página, y `order` la sitúa. Los grupos siguen el camino del lector: tutoriales, conceptos básicos, componentes, herramientas, funciones de plataforma, compilación y publicación, y después escribir componentes y contribuir. Una página sin grupo, como la introducción, va antes.
- El diseño muestra el título y la descripción, así que el cuerpo empieza en `##`.

Enlaza páginas con enlaces `.md` relativos (`[Pruebas](testing.md#ejecutar-en-una-plataforma)`); el sitio los convierte en sus URL. Cada página responde una pregunta; cómo funciona NSGo por dentro queda en `docs/architecture/`.

## Escribir una página

Los lectores buscan la tarea que tienen delante, así que una página empieza por lo que necesita la mayoría y deja el resto para después:

1. **Primero el caso común.** Abre con el comando o código más corto que funcione, con una o dos frases de contexto; lo experimental u obligatorio se dice aquí.
2. **Una tarea por sección.** Nombra cada `##` por lo que quiere hacer el lector («Vista previa y subida»), con una frase sobre lo que hace, su código y luego viñetas breves.
3. **Tablas y listas antes que prosa** para opciones, plataformas, límites y qué funciona dónde. Un párrafo contiene una idea, en pocas frases.
4. **Breve y llano.** Frases cortas con palabras corrientes; quita lo que el lector no echaría de menos. Cómo decide la herramienta, los límites de tiempo y los casos raros quedan en `docs/architecture/`, los comentarios del código y la skill.

Divide una página que cubre dos cosas que el lector busca por separado, como los miniprogramas y los minijuegos. Conserva los encabezados que enlazan otras páginas, la skill o los README.

## El sitio web

El código fuente de nsgo.dev está en [nsgo-website](https://github.com/nsgo-dev/nsgo-website), cuya compilación lee `docs/public/`, `benchmark/results/`, `examples/gallery` y `examples/previews` de este repositorio. Fusionar un cambio aquí no lo publica: un mantenedor ejecuta a mano el [Website workflow](https://github.com/nsgo-dev/nsgo-website/actions/workflows/website.yml). Para ejecutar el sitio tú mismo, con [Bun](https://bun.com) 1.4 o posterior:

```sh
git clone https://github.com/nsgo-dev/nsgo-website
cd nsgo-website/source
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

Asigna a `NSGO_WEBSITE_REPOS` una carpeta que contenga tu copia como `<folder>/nsgo-dev/nsgo` para ver tus propios cambios en lugar de `main`. El [README](https://github.com/nsgo-dev/nsgo-website#readme) del sitio explica cómo se construye y publica.

## Para agentes

El sitio web también publica las páginas en inglés para modelos de lenguaje: `/llms.txt` las lista, `/llms-full.txt` las contiene todas y `/docs/<page>.md` una, con enlaces absolutos y sin las marcas de los bloques de código ([`llms.ts`](https://github.com/nsgo-dev/nsgo-website/blob/main/source/src/lib/llms.ts)). Siguen a las páginas sin paso propio.

`skills/nsgo/` es la skill que instalan los agentes con `bunx skills add nsgo-dev/nsgo`: `SKILL.md` con las reglas que sigue una app, y `references/` que se leen cuando una tarea las necesita. Cámbiala en el mismo cambio que la documentación cuando cambie lo que escribe una app, los comandos de la herramienta, las pruebas o el empaquetado; limítala a lo que un agente debe seguir y enlaza la documentación para el resto. `go tool nsgo test -run TestSkills .` comprueba su front matter, sus enlaces y cada nombre de NSGo que menciona.
