---
title: Miniprogramas e minijogos
description: Compile apps Go como miniprogramas e minijogos do WeChat, QQ, Alipay e Douyin, visualize, envie e use as APIs dos seus hosts.
group: Compilação e publicação
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

Cada alvo grava um projeto para a ferramenta de desenvolvedor de sua plataforma, também em `dist/releases/miniprogram/<platform>`, que `-run` e `dev` abrem; `dev` recompila quando você salva, e a ferramenta recarrega:

| Alvo | Plataforma | Ferramenta |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), com sua porta de serviço ligada (Settings, Security) |
| `miniprogram_qq` | QQ | [Ferramenta de desenvolvedor do QQ](https://q.qq.com/wiki/tools/devtool/), no macOS |
| `miniprogram_alipay` | Alipay | [Mini Program Studio da Alipay](https://opendocs.alipay.com/mini/ide/download), no macOS |
| `miniprogram_douyin` | Douyin e outros aplicativos da ByteDance | [Ferramenta de desenvolvedor do Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), no macOS |

`miniprogram.appid` fornece o AppID do miniprograma em cada plataforma (`wechat`, `qq`, `alipay`, `douyin`); sem um, o WeChat DevTools o exibe com seu AppID de visitante e as outras ferramentas pedem um. No WeChat, `-run` e cada recompilação de `dev` fecham e reabrem automaticamente o projeto pela CLI, para que o DevTools compile os arquivos novos. Isso foi verificado com o DevTools 2.01.2510290. A barra de navegação da plataforma exibe o título do aplicativo; com `custom_navigation`, o aplicativo preenche a página e sua área segura o mantém livre do botão de menu. O aplicativo lê o sistema operacional do telefone com `Env.Simulated` verdadeiro, como na web com `--nsgo-os`: as páginas de uma pilha exibem seu próprio `Header`, pois nenhum cabeçalho do sistema o substitui. QQ, Alipay e Douyin ainda não foram testados em suas ferramentas, e o Alipay ainda não recebe voltar pelo aplicativo, quadros-chave ou a altura do teclado.

Miniprogramas são experimentais. Um miniprograma executa apenas aplicativos Go, e as plataformas limitam o módulo comprimido do aplicativo a 2 MB: um aplicativo de poucas telas em `base` cabe, como faz `examples/gallery-miniprogram`, enquanto um dos controles de `ui` ainda não cabe, e `build` avisa quando não couber. Shaders não desenham nada ali, e web views, vídeos, componentes nativos e arquivos de fonte do aplicativo ainda não são exibidos.
