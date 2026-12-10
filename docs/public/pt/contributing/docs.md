---
title: Documentação e site
description: Escreva uma página desta documentação, traduza-a, execute o site e mantenha atualizada a skill dos agentes.
group: Contribuir
order: 113
---

## Uma página

Esta documentação é o Markdown em `docs/public/`, legível como está no GitHub. A pasta de cada idioma espelha `en/` caminho por caminho; uma página que falta em um idioma mostra a inglesa com um aviso. Cada página começa com front matter:

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group` é o grupo da página na barra lateral, no idioma da página, e `order` a posiciona. Os grupos seguem o caminho do leitor: tutoriais, conceitos principais, componentes, ferramentas, recursos de plataforma, compilação e publicação, depois escrevendo componentes e contribuir. Uma página sem grupo, como a introdução, vem antes.
- O layout mostra o título e a descrição, então o corpo começa em `##`.

Ligue páginas com links `.md` relativos (`[Testes](testing.md#executar-em-uma-plataforma)`); o site os transforma em suas URLs. Cada página responde a uma pergunta; como o NSGo funciona por dentro fica em `docs/architecture/`.

## Escrever uma página

Os leitores procuram a tarefa que têm à frente, então uma página começa pelo que a maioria precisa e deixa o resto para depois:

1. **O caso comum primeiro.** Abra com o comando ou código mais curto que funcione, com uma ou duas frases de contexto; o que é experimental ou obrigatório é dito aqui.
2. **Uma tarefa por seção.** Nomeie cada `##` pelo que o leitor quer fazer ("Pré-visualizar e enviar"), com uma frase sobre o que ela faz, seu código e depois tópicos curtos.
3. **Tabelas e listas em vez de prosa** para opções, plataformas, limites e o que funciona onde. Um parágrafo tem uma ideia, em poucas frases.
4. **Curto e simples.** Frases curtas, com palavras do dia a dia; corte o que o leitor não sentiria falta. Como a ferramenta decide, limites de tempo e casos raros ficam em `docs/architecture/`, nos comentários do código e na skill.

Divida uma página que cobre duas coisas que o leitor procura separadamente, como miniprogramas e minijogos. Mantenha os títulos para os quais outras páginas, a skill ou os READMEs apontam.

## O site

O código-fonte do nsgo.dev está em [nsgo-website](https://github.com/nsgo-dev/nsgo-website), cujo build lê `docs/public/`, `benchmark/results/`, `examples/gallery` e `examples/previews` deste repositório. Mesclar uma mudança aqui não a publica: um mantenedor executa o [Website workflow](https://github.com/nsgo-dev/nsgo-website/actions/workflows/website.yml) manualmente. Para executar o site você mesmo, com [Bun](https://bun.com) 1.4 ou superior:

```sh
git clone https://github.com/nsgo-dev/nsgo-website
cd nsgo-website/source
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

Defina `NSGO_WEBSITE_REPOS` como uma pasta que contenha seu checkout em `<folder>/nsgo-dev/nsgo` para ver suas próprias mudanças em vez de `main`. O [README](https://github.com/nsgo-dev/nsgo-website#readme) do site explica como ele é construído e publicado.

## Para agentes

O site também publica as páginas em inglês para modelos de linguagem: `/llms.txt` as lista, `/llms-full.txt` contém todas e `/docs/<page>.md` contém uma, com links absolutos e sem as marcas dos blocos de código ([`llms.ts`](https://github.com/nsgo-dev/nsgo-website/blob/main/source/src/lib/llms.ts)). Elas seguem as páginas sem passo próprio.

`skills/nsgo/` é a skill que os agentes instalam com `bunx skills add nsgo-dev/nsgo`: `SKILL.md` com as regras que um app segue, e `references/` lidas quando uma tarefa precisa. Mude-a na mesma mudança que a documentação quando mudar o que um app escreve, os comandos da ferramenta, os testes ou o empacotamento; limite-a ao que um agente precisa seguir e aponte a documentação para o resto. `go tool nsgo test -run TestSkills .` verifica seu front matter, seus links e cada nome do NSGo que ela menciona.
