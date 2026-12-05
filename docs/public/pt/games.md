---
title: Jogos
description: Marque um app como jogo, leia controles e use o Game Center e o Play Games.
group: Recursos de plataforma
order: 70
---

## Marcar um jogo

No `nsgo.yaml`:

```yaml
game: true     # Game Mode and the games category
gamepad: true  # the app takes game controllers
```

Para motores, cenas e modelos, veja o [NSGo Game](https://github.com/nsgo-dev/game). Para WeChat e Douyin, veja [minijogos](building/mini-games.md).

## Controles

O pacote `gamepad` lê controles no layout padrão, em desktops, iOS, Android e navegadores. Leia-o em um loop de quadros:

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

- `gamepad.Pads(cx)` lista os controles conectados, com sua `Family` (Xbox, PlayStation, Nintendo) e se podem vibrar (`CanRumble`).
- `gamepad.Rumble` vibra; para sozinho após a duração ou quando o app sai do primeiro plano.
- `gamepad.EnableFocusNavigation(cx)` deixa o controle mover o foco pelos menus; `gamepad.CaptureInput(cx)` pausa isso durante o jogo.

## Serviços de jogos

O pacote `gameservices` conecta o jogador ao Game Center ou ao Google Play Games e informa conquistas e pontuações:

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

- `LoadScores` lê os placares; `ShowAchievements` e `ShowLeaderboard` abrem as telas do sistema.
- O Android precisa da biblioteca Play Games Services v2 e do ID do projeto no manifesto:

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

Nos demais, `cx.Env().CanUseGameServices()` é false. Os testes usam uma simulação com `App.SetGameServicesPlayer` e afins.
