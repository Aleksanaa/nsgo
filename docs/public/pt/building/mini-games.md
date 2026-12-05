---
title: Minijogos
description: Execute jogos Go como minijogos do WeChat e Douyin.
group: Compilação e publicação
order: 90
---

Experimental. Um minijogo não tem páginas: o Go pinta o app inteiro em um canvas, o que combina com jogos em tempo real. Nenhuma ferramenta das plataformas executou um ainda.

## Executar

```sh
nsgo dev -target minigame_wechat
```

Use `minigame_douyin` para o Douyin, ou `minigame` para compilar os dois. Isso abre o jogo na ferramenta de desenvolvimento da plataforma. Envie-o como [um miniprograma](mini-programs.md#pré-visualizar-e-enviar).

## Configurar

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # ou portrait, o padrão
  subpackages:                # recursos fora do pacote principal de 4 MB
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

Um minijogo tem seu próprio AppID, não o do seu miniprograma. A ferramenta do WeChat não abre um jogo sem um; enquanto isso, serve um AppID de teste do [sandbox](https://developers.weixin.qq.com/sandbox).

## O que funciona

- Toques, toques longos e rolagem com inércia e ricochete
- Canvas, imagens, campos de texto com o teclado da plataforma, som, fontes, háptica, área de transferência e links
- `net/http`, `fetch` e `WebSocket`

Ainda não: transições, que trocam na hora; máscaras e filtros; o botão de voltar; troca de tema; `core.Download`; e `Scope.Secrets` no Douyin.

## Evitar a cápsula

Os botões de menu e fechar do host cobrem o canto superior direito e recebem seus toques. Mantenha seus botões fora de `miniprogram.MenuButton(cx)`, o quadro deles.

## Tamanho

O pacote principal comporta no máximo 4 MB, e o jogo inteiro 30 MB no WeChat ou 20 MB no Douyin. O `build` diz o que está grande demais.

Mova recursos grandes para `subpackages`, por arquivo, pasta ou padrão em `resources/`. Um subpacote carrega na primeira vez que o jogo lê um de seus arquivos, ou antes de começar com `preload: true`.

## Shaders

Um jogo que compila shaders ou usa `gpu` desenha com WebGL 2. Os outros desenham em 2D e ficam cerca de 0,5 MB menores. Defina `webgl: false` ou `true` para escolher você mesmo.

- O WeChat no iOS só tem WebGL 2 no modo de alto desempenho: ative-o para o jogo no console MP, defina `ios_high_performance: true` e teste em um iPhone.
- Onde o WebGL 2 falha, os shaders não desenham nada e `Env.SupportsGPU()` é false.

## Rede

`net/http`, `fetch` e `WebSocket` funcionam sem mudanças. Adicione seus domínios `https` e `wss` à lista de permissões do jogo no console MP. O WeChat não envia `PATCH` e mantém no máximo 5 sockets abertos.

## Ranking de amigos

Defina `minigame.friend_ranking: true`. Salve a pontuação de cada jogador com `SetCloudStorage` e desenhe as dos amigos em uma imagem com `ShowRanking`:

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

Ele vem desativado, porque impede o jogo de ler seus próprios canvas. O Douyin usa `ttgame` em vez de `wxgame`. As outras APIs do host, como anúncios e pagamentos, estão em [Miniprogramas](mini-programs.md#apis-do-host-para-miniprogramas-e-minijogos).
