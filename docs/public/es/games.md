---
title: Juegos
description: Marca una app como juego, lee mandos y usa Game Center y los servicios de Play Juegos.
group: Funciones de plataforma
order: 72
---

Establece `game: true` en `nsgo.yaml` para un juego. Android clasifica la aplicación como juego y utiliza las optimizaciones del modo Juego del sistema. macOS e iOS activan el modo Juego, macOS usa de forma predeterminada la categoría Juegos y Linux añade `Game` a la entrada de escritorio. Un valor explícito de `macos.category` o una clave de modo Juego en `apple.info` tiene prioridad.

Establece `gamepad: true` cuando tu aplicación gestione un mando de juego físico. Android declara opcionales tanto el mando como la pantalla táctil. macOS, iOS y tvOS declaran el perfil Extended Gamepad, y tvOS también el Micro Gamepad del Siri Remote, teniendo prioridad las claves de controlador en `apple.info`.

## Mandos de juego

El paquete `gamepad` lee los mandos de juego conectados con la distribución Standard Gamepad del W3C (de `ButtonSouth`/`ButtonA` a `ButtonHome`, `AxisLeftX`/`AxisLeftY`/`AxisRightX`/`AxisRightY`). `cx.Env().SupportsGamepads()` informa de si el destino admite mandos (macOS, iOS, Windows, Linux, Android y navegadores con la Gamepad API).

`gamepad.Pads(cx)` es una lectura reactiva con seguimiento que vuelve a renderizar los ámbitos cuando los mandos se conectan o se desconectan, sin volver a renderizar con los cambios de botones o palancas. Cada `gamepad.Pad` expone su `Family` (`FamilyXbox`, `FamilyPlayStation`, `FamilyNintendo` o `FamilyGeneric`, también clasificada mediante `gamepad.DetectFamily`), los `VendorID` y `ProductID` USB donde la plataforma los informa, y `CanRumble` para la compatibilidad con motores hápticos. Dentro de un bucle de `RequestAnimationFrame`, `gamepad.State(cx, id)` devuelve los botones del mando (`[0, 1]`, con `Pad.Pressed` en true a partir de `>= 0.5`) y los ejes (`[-1, 1]`, negativos a la izquierda/arriba y positivos a la derecha/abajo), capturados una vez por fotograma de pantalla.

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)` acciona los motores de vibración de baja frecuencia (pesado/izquierdo) y de alta frecuencia (ligero/derecho) con intensidades limitadas a `[0, 1]`, sustituyendo cualquier vibración en curso en ese mando y deteniéndose automáticamente después de `duration`, cuando la aplicación pasa a segundo plano o pierde el foco (`cx.Env().Lifecycle() != core.LifecycleActive`), cuando `cx` se desecha o cuando el mando se desconecta. `gamepad.StopRumble(cx, id)` detiene la vibración antes de tiempo; los mandos con `CanRumble == false` ignoran limpiamente las llamadas de vibración.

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

Llama a `gamepad.EnableFocusNavigation(cx)` para activar la navegación por las paradas de foco nativas con un mando (la cruceta y la palanca izquierda mueven el foco, `ButtonSouth` activa el control enfocado y `ButtonEast` activa la acción de volver). Las vistas de juego activas llaman a `gamepad.CaptureInput(cx)` para pausar la navegación por el foco mientras están montadas.

## Servicios de juego

El paquete `gameservices` proporciona una API independiente del proveedor para el inicio de sesión del jugador, los logros, las clasificaciones y las superposiciones nativas de Game Center / Play Games donde `cx.Env().CanUseGameServices()` es true. Cada función de retorno se ejecuta en la goroutine del motor, de modo que puede establecer señales directamente sin bloquear fotogramas.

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

`gameservices.ReportAchievement` limita el progreso a `0..100` (`100` desbloquea el logro). `gameservices.LoadScores` lee filas `gameservices.ScoreEntry` clasificadas para `Global` o `Friends` en `AllTime`, `Week` o `Today`, y `gameservices.ShowAchievements` y `gameservices.ShowLeaderboard` abren las superposiciones nativas de la plataforma. macOS, iOS y tvOS acceden a GameKit mediante purego; Android accederá a Play Games Services a través de un gancho del entorno de ejecución Java que aún no está en el entorno de ejecución, así que por ahora informa de `CanUseGameServices() == false`; Windows, Linux, la web, watchOS y los miniprogramas informan de `CanUseGameServices() == false` y responden `gameservices.ErrUnsupported`.

En las pruebas, activa los servicios de juego con `nsgotest.Environment(core.Environment{CanUseGameServices: true})` y controla la simulación aislada de cada aplicación con `App.SetGameServicesPlayer`, `App.SetGameServicesFriends`, `App.SeedLeaderboardScores`, `App.SetGameServicesError`, `App.GameServicesAchievements`, `App.GameServicesScores`, `App.GameServicesShownAchievements` y `App.GameServicesShownLeaderboards`.
