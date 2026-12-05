---
title: Endereços do app
description: Leia e atualize o endereço de um app web pelo histórico do navegador.
group: Conceitos principais
order: 34
---

## Ler e definir o endereço

`cx.AppURL()` lê o endereço do app, como `/films/42`. Na web, é a URL da página, então recarregar ou um link compartilhado pode abrir a mesma tela. O app decide qual tela um endereço mostra.

```go
func Root(cx *core.Scope) core.Node {
    return core.View{Children: []core.Node{
        core.Text{ContentFunc: cx.AppURL},
        base.Button{Label: "Open film", OnPress: func(core.PressEvent) {
            if err := cx.SetAppURL("/films/42", core.AppURLOptions{
                History: core.HistoryPush,
            }); err != nil {
                // Show the error in the app's usual way.
            }
        }},
    }}
}
```

- `SetAppURL` substitui a entrada atual do navegador; `HistoryPush` adiciona uma.
- `cx.OnAppURLChange` ouve voltar, avançar e edições do endereço.
- O botão de voltar do navegador continua fechando modais e desempilhando pilhas.

Nas outras plataformas, `AppURL` guarda o último link com que o app foi aberto.

## Servir deep links

Para caminhos como `/films/42`, defina onde o app está publicado e faça o servidor responder às rotas do app com `index.html`:

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
