---
title: Jogos
description: Marque um app como jogo, leia controles e use o Game Center e os serviços do Play Games.
group: Recursos de plataforma
order: 72
---

Defina `game: true` em `nsgo.yaml` para um jogo. O Android classifica o aplicativo como jogo e usa as otimizações do Modo de Jogo do sistema. macOS e iOS habilitam o Modo de Jogo, o macOS usa por padrão a categoria Games e o Linux adiciona `Game` à entrada de desktop. Um `macos.category` explícito ou chave de Modo de Jogo em `apple.info` tem precedência.

Defina `gamepad: true` quando seu aplicativo lidar com um gamepad de hardware. O Android declara tanto gamepad quanto touchscreen como opcionais. macOS, iOS e tvOS declaram o perfil Extended Gamepad, e o tvOS também declara o Micro Gamepad do Siri Remote, com chaves de controle em `apple.info` tendo precedência.

## Controles de jogo

O pacote `gamepad` lê controles de jogo conectados no layout W3C Standard Gamepad (de `ButtonSouth`/`ButtonA` até `ButtonHome`, `AxisLeftX`/`AxisLeftY`/`AxisRightX`/`AxisRightY`). `cx.Env().SupportsGamepads()` informa se o alvo suporta controles (macOS, iOS, Windows, Linux, Android e navegadores com a Gamepad API).

`gamepad.Pads(cx)` é uma leitura reativa rastreada que renderiza novamente os escopos quando controles se conectam ou desconectam, sem renderizar novamente em mudanças de botões ou alavancas. Cada `gamepad.Pad` expõe sua `Family` (`FamilyXbox`, `FamilyPlayStation`, `FamilyNintendo` ou `FamilyGeneric`, também classificada via `gamepad.DetectFamily`), o `VendorID` e o `ProductID` USB onde a plataforma os relata, e `CanRumble` para suporte a motores hápticos. Dentro de um loop de `RequestAnimationFrame`, `gamepad.State(cx, id)` retorna os botões do controle (`[0, 1]`, com `Pad.Pressed` verdadeiro em `>= 0.5`) e os eixos (`[-1, 1]`, negativo para esquerda/cima e positivo para direita/baixo), capturados uma vez por quadro de exibição.

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)` aciona os motores de vibração de baixa frequência (pesado/esquerdo) e de alta frequência (leve/direito) com intensidades limitadas a `[0, 1]`, substituindo qualquer vibração em andamento nesse controle e parando automaticamente após `duration`, quando o aplicativo vai para segundo plano ou perde o foco (`cx.Env().Lifecycle() != core.LifecycleActive`), quando `cx` é descartado ou quando o controle se desconecta. `gamepad.StopRumble(cx, id)` interrompe a vibração antes; controles com `CanRumble == false` ignoram as chamadas de vibração sem erros.

```go
var loop func(time.Time)
loop = func(time.Time) {
	if pad, ok := gamepad.State(cx, 0); ok {
		move(pad.Axes[gamepad.AxisLeftX], pad.Axes[gamepad.AxisLeftY], pad.Pressed(gamepad.ButtonA))
		if hit {
			gamepad.Rumble(cx, pad.ID, 0.8, 0.3, 180*time.Millisecond)
		}
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

Chame `gamepad.EnableFocusNavigation(cx)` para optar por navegar entre as paradas de foco nativas com um controle (o direcional e a alavanca esquerda movem o foco, `ButtonSouth` ativa o controle focado e `ButtonEast` aciona voltar). Views de jogabilidade ativas chamam `gamepad.CaptureInput(cx)` para pausar a navegação por foco enquanto estão montadas.

## Serviços de jogos

O pacote `gameservices` fornece uma API independente de provedor para login do jogador, conquistas, placares e as sobreposições nativas do Game Center / Play Games onde `cx.Env().CanUseGameServices()` é verdadeiro. Todo callback roda na goroutine do engine, então pode definir signals diretamente sem bloquear quadros.

```go
if cx.Env().CanUseGameServices() {
	gameservices.Authenticate(cx, func(p gameservices.Player, err error) {
		if err == nil && p.Authenticated {
			playerName.Set(p.DisplayName)
			gameservices.ReportAchievement(cx, "first-run", 100, nil)
			gameservices.SubmitScore(cx, "high-scores", 1250, nil)
		}
	})
}
```

`gameservices.ReportAchievement` limita o progresso a `0..100` (`100` desbloqueia a conquista). `gameservices.LoadScores` lê linhas classificadas de `gameservices.ScoreEntry` para `Global` ou `Friends` em `AllTime`, `Week` ou `Today`, e `gameservices.ShowAchievements` e `gameservices.ShowLeaderboard` abrem as sobreposições nativas da plataforma. macOS, iOS e tvOS acessam o GameKit via purego; o Android acessará o Play Games Services por meio de um hook de runtime Java que ainda não está no runtime, então por enquanto relata `CanUseGameServices() == false`; Windows, Linux, a web, watchOS e mini programas relatam `CanUseGameServices() == false` e respondem `gameservices.ErrUnsupported`.

Em testes, ative os serviços de jogos com `nsgotest.Environment(core.Environment{CanUseGameServices: true})` e controle a simulação isolada de cada aplicativo com `App.SetGameServicesPlayer`, `App.SetGameServicesFriends`, `App.SeedLeaderboardScores`, `App.SetGameServicesError`, `App.GameServicesAchievements`, `App.GameServicesScores`, `App.GameServicesShownAchievements` e `App.GameServicesShownLeaderboards`.
