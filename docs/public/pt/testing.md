---
title: Testes
description: Teste um app como um usuário o usa, sem janela ou em uma janela nativa.
group: Ferramentas
order: 56
---

## Um teste

`nsgotest` inicia o app sem janela. Um teste encontra controles pelo texto, papel ou ID de teste e os usa como uma pessoa:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

`TestMain` precisa chamar `nsgotest.Main`, que permite rodar os mesmos testes em plataformas reais. Para preparar e limpar em volta dos testes, use `MainFunc`:

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

Um app iniciado com uma função, `nsgo.Run(func(app *core.Scope) {...})`, é testado com `nsgotest.StartApp`. Um agente também pode [gravar um teste](debugging.md#gravar-um-teste) para você.

## Encontrar views

| Seletor | Encontra |
| --- | --- |
| `text:Save` | Uma view que mostra esse texto |
| `id:save` | O `TestID` de uma view |
| `role:header Inbox` | Um papel, com um nome |
| `label:Delete` | Um rótulo acessível |
| `id:list >> text:Milk` | Uma correspondência dentro de outra |

`app.Find` retorna a única correspondência, `app.Exists` verifica, e `app.Texts` lista o texto.

## Passos

- **Tocar e digitar**: `Press`, `DoublePress`, `LongPress`, `Type`, `Clear`, `Key("mod+a")`.
- **Ponteiro**: `Hover`, `RightClick`, `Drag`, `DragTo`, `Pan`, `Pinch`, `Scroll`, `ScrollIntoView`.
- **Foco**: `Focus`, depois `Key("Return")`.
- **Menus e alertas**: `ChooseMenu`, `ChoosePopup`; `Alerts()` lista alertas e `Answer` escolhe uma ação. Um alerta sem resposta recebe sua ação de cancelar.
- **Janelas**: `Surfaces()` lista janelas, painéis e ícones de bandeja; `Surface("title:Settings")` age sobre um. `CloseWindow` e `RequestQuit` testam o fechamento.
- **Sistema**: `OpenLinks`, `ReceiveShare`, `DropFiles`, `DragFilesOut` e os pedidos que o app fez, como `app.Shares`.
- **Controles de jogo**: `ConnectGamepad`, `SetGamepadButton` e `SetGamepadAxis`.
- **Do lado do app**: `app.Post(fn)` executa código na goroutine do app.

Cada passo espera até o app se estabilizar e suas animações terminarem.

### Simulações

- `nsgotest.NewHTTPTransport` responde a requisições HTTP no processo, sem janela e na web.
- `nsgotest.Storage` inicia com dados salvos; `nsgotest.Environment` define plataforma, aparência, idioma de interface e mais; `nsgotest.Locale` e `nsgotest.Idiom` definem uma coisa só.
- Execuções sem janela usam o idiom de celular; passe `nsgotest.Idiom(core.IdiomDesktop)` para layouts de desktop.

## Tempo

O app roda em um relógio de teste que começa em 2026-01-01 e só avança quando o teste o avança. `app.Advance(d)` dispara os timers conforme vencem. `app.FastForward(d)` salta adiante.

- Marque o tempo no app com `cx.Now()` e `cx.WallTime()`, não `time.Now()`, para os testes poderem movê-lo.
- Espere trabalho de outras goroutines com `app.WaitFor`, `WaitForGone` ou `WaitUntil`; seus timeouts são em tempo real.
- `nsgotest.WallTime(t0)` define a data de hoje, para telas que dependem dela.
- `nsgotest.ManualFrames()` para as animações para você inspecioná-las no meio com `Advance`.

## Executar os testes

```sh
nsgo test
```

- `-run` escolhe testes; `-failfast` para na primeira falha.
- `-junit report.xml` escreve um relatório; `-trace` mostra as atualizações de cada passo.
- `-bench` executa benchmarks; `-json` repassa a saída do `go test`.
- `nsgo test . ./cmd/...` aceita padrões de pacotes; sem nenhum, testa tudo abaixo.
- Flags depois de `--` vão para o `go test`: `nsgo test ./pkg -- -count=3`.
- `-timeout 20m` antes do caminho define o limite de tempo do Go por pacote; `-timeout 0` desativa o limite. Se omitido, vale o padrão do Go. Um `-- -timeout=30m` depois do caminho tem prioridade.
- Faça fuzzing com `nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`.

Mexa em sinais e escopos só a partir da goroutine do app; use `cx.Post` a partir de workers. Os testes detectam violações.

## Executar em uma plataforma

Os mesmos testes rodam em uma janela real, com a entrada da própria plataforma:

```sh
nsgo test -target macos
```

Alvos: `macos`, `windows`, `linux`, `web`, `ios`, `ios_simulator`, `tvos_simulator`, `watchos_simulator`, `android` ou `all`.

- `app.Screenshot("en/library")` salva um PNG em `.nsgo/test/screenshots/<target>/`. `app.Capture()` retorna a imagem.
- Janelas de teste não roubam o foco do app em que você trabalha. `-activate` permite, quando um teste precisa.
- Em celulares, os testes se instalam ao lado do seu app e são removidos depois.
- `-timeout` define o prazo de cada teste, três minutos por padrão.
- `-env KEY=VALUE` passa uma variável aos testes, mesmo em um celular.
- `nsgotest.Measure()` roda no relógio real, para medir velocidade; `app.Mark` rotula leituras e `nsgotest.ProcessMemory()` lê a memória.
- Dentro de uma visualização web, `page.SendInput(core.WebClick(...))` envia cliques e teclas reais; `Env.CanSendWebInput` diz o que a plataforma suporta.

Coloque as flags do NSGo antes do diretório: `nsgo test -target web ./app`.

## Desenhos sem janela

`nsgotest.Render` transforma o desenho gravado de um canvas em imagem, sem janela, para comparar pixels:

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` usa as métricas de texto reais do sistema em desktops.
- `GPUReadPixels` lê os pixels de uma view de GPU; a GPU por software é exata em uma arquitetura, então permita uma pequena tolerância entre máquinas.
- `nsgotest.NoGPU()` testa o modo sem GPU.
- `nsgotest.TranslateShader` verifica se um shader compila para todos os backends.

## Widgets e Live Activities

`nsgotest.Widgets(true)` grava o que o app publica; `app.Widgets()` lê as linhas do tempo. `nsgotest.LiveActivities(true)` grava as Live Activities; `app.LiveActivities()` as lê. Passar `false` testa o caso indisponível.

## Relatórios de mídia

`app.Play(selector, core.VideoInfo{Duration: time.Second})` informa um vídeo carregado. `app.NowPlaying()` lê o que o app publicou nos controles de mídia do sistema, e `app.MediaCommand` envia um comando a ele.

## Testes TSX

Os arquivos `*.test.tsx` de um app NSGo TSX rodam com seus testes Go; veja [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
