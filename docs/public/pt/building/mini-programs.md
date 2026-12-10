---
title: Miniprogramas
description: Execute apps Go como miniprogramas do WeChat, QQ, Alipay e Douyin, e envie-os.
group: Compilação e publicação
order: 89
---

Experimental. Um app Go, não um app TSX, roda como miniprograma. Para jogos em tempo real, compile um [minijogo](mini-games.md).

## Executar

```sh
nsgo dev -target miniprogram_wechat
```

Isso abre o app na ferramenta de desenvolvimento da plataforma e o recompila ao salvar.

| Alvo | Ferramenta de desenvolvimento |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), com a porta de serviço ativada (Configurações → Segurança) |
| `miniprogram_qq` | [Ferramenta do QQ](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Ferramenta do Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

Informe o AppID de cada plataforma no `nsgo.yaml`. Sem ele, o WeChat pré-visualiza com um AppID de convidado.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # recursos mantidos fora do pacote principal de 2 MB
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## Limites

- **2 MB por pacote.** O pacote principal e cada subpacote precisam caber em 2 MB cada um. Quando um módulo excede 2 MB comprimido, o `nsgo build` o divide automaticamente após a vinculação em subpacotes (`nsgo-app`, `nsgo-app-1`, … e blobs opcionais `nsgo-data-0`), salvo se `wasm.split: off` estiver definido no `nsgo.yaml`. Use `wasm.mode` (`shared` por padrão, `memregs` quando um host não consegue importar globais WebAssembly mutáveis entre instâncias, ou `data` para manter um único `.wasm` com subpacotes de dados externalizados) e `core.Deferred` / `wasm.chunks` para adiar telas pesadas para subpacotes sob demanda (opcionalmente agrupados com `miniprogram.subpackages` via `subpackage:`). Mova recursos grandes para `miniprogram.subpackages` por arquivo, pasta ou padrão `path.Match` em `resources/`: um subpacote é carregado na primeira vez em que o app lê um de seus arquivos (`Scope.ReadAsset`, imagens, vídeos ou fontes empacotadas), ou antes do app iniciar com `preload: true`.
- **Indisponíveis**: visualizações web, componentes nativos próprios, shaders e `gpu`.
- **Canvas**: QQ, Alipay e Douyin enviam um canvas como imagem a cada mudança, então a animação engasga. O WeChat desenha canvas animados ao vivo.
- **Testado só no WeChat.** No Alipay, voltar, keyframes e a altura do teclado ainda não funcionam.

## Bom saber

- A barra de navegação da plataforma mostra o título do app. `miniprogram.custom_navigation: true` deixa o app ocupar a página.
- O Alipay e versões antigas do Douyin não têm fonte aleatória segura, então `Env.HasSecureRandom()` é false neles. Gere chaves e tokens no seu servidor.
- Para `Speak` no WeChat, ative o plugin WechatSI (`wx069ba97219f66d99`) no console MP e defina `miniprogram.wechat_speech_plugin: "0.3.5"`.

## Pré-visualizar e enviar

Só WeChat e Douyin, para miniprogramas e [minijogos](mini-games.md). Compile antes:

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

Instale a ferramenta da plataforma e faça login uma vez:

| Plataforma | Instalar | Fazer login |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | Defina `NSGO_MINIPROGRAM_UPLOAD_KEY` com a chave de upload de código (console MP → Configurações de desenvolvimento) |
| WeChat, sem chave | — | Faça login no WeChat DevTools |
| Miniprogramas do Douyin | `npm i -g tt-ide-cli` | `tma login` |
| Minijogos do Douyin | `npm i -g tt-minigame-ide-cli` | `tmg login` |

O AppID vem do `nsgo.yaml`; `NSGO_MINIPROGRAM_APP_ID` o substitui. Se o WeChat recusar o IP desta máquina, o erro indica o endereço a adicionar à lista de permissões da chave.

## APIs do host para miniprogramas e minijogos

O pacote `miniprogram` alcança o que WeChat e Douyin oferecem para compartilhamento, anúncios, pagamentos, mensagens de assinatura, ranking de amigos e o botão do clube de jogos. Nos demais, suas chamadas retornam `miniprogram.ErrUnsupported`.

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "Beat level " + level.Get(), Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| API | Minijogo WeChat | Miniprograma WeChat | Minijogo Douyin | Miniprograma Douyin |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **Compartilhamento**: o menu de compartilhar compartilha o cartão que `OnShareRequest` retorna, e o cartão abre o app com sua `Query`, que `LaunchOptions` e `OnShow` leem.
- **Pagamentos**: o servidor do app assina os campos de `RequestPayment`. Confirme cada pedido no servidor antes de entregá-lo.
- **Ranking de amigos**: veja [minijogos](mini-games.md#ranking-de-amigos).
- **Verificar a plataforma**: `miniprogram.Current()` diz se o app roda como miniprograma ou minijogo, e em qual plataforma. Use-o para esconder o que a revisão recusa, como links para fora do app.
