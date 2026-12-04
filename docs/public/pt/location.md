---
title: Localização e movimento
description: Leia localização e movimento, conte passos, monitore regiões e registre movimento em segundo plano.
group: Recursos de plataforma
order: 70
---

`cx.Locate` obtém uma posição, `cx.WatchLocation` transmite posições e `cx.WatchMotion` transmite amostras do acelerômetro, do giroscópio, do magnetômetro e do movimento combinado do dispositivo. Cada um retorna um `*core.SensorStream` cujo `Stop` o cancela, assim como o término do escopo que o iniciou; os callbacks rodam na goroutine do engine. As permissões são `core.PermissionLocation`, `PermissionBackgroundLocation` e `PermissionMotion` ([permissões](permissions.md)): iniciar um fluxo nunca pergunta, e um fluxo sem sua permissão falha com `core.SensorNotAllowed`.

```go
cx.RequestPermission(core.PermissionLocation, func(s core.PermissionStatus) {
	if !s.Allowed() {
		return
	}
	cx.Locate(core.LocationOptions{}, func(f core.LocationFix, err error) {
		if err == nil {
			showPosition(f.Latitude, f.Longitude, f.Approximate)
		}
	})
})
```

`Locate` espera por uma nova posição, 30 segundos por padrão (`Timeout`); apenas `MaxAge` permite que ele use uma em cache, que indica isso com `Cached` e `Age`. `Approximate` identifica uma posição que o usuário permitiu apenas de forma aproximada; o Android atualiza essa posição no máximo a cada dez minutos, então dê a `Locate` um `MaxAge` para ela ali. As coordenadas são WGS 84; uma medição que o provedor não tem fica com `Valid` falso, e `Altitude` é elipsoidal, enquanto `MSLAltitude` é acima do nível médio do mar. O movimento usa os eixos naturais do dispositivo, aceleração em m/s² (+9.81 em z com a tela para cima), rotação em rad/s e campo magnético em µT, a cada 20 ms por padrão, limitado entre 10 ms e 1 s. Sob carga, um fluxo mantém a amostra mais recente por sensor e conta as que substituiu em `Dropped`.

Os fluxos continuam enquanto o aplicativo está inativo e pausam em segundo plano, marcando a primeira amostra depois disso com `Gap`; um `Locate` pendente mantém o restante de seu tempo limite. `LocationOptions.Background` mantém um fluxo de localização em segundo plano sob `PermissionBackgroundLocation`: aplicativos Apple adicionam o modo de segundo plano `location`, e no Android um serviço em primeiro plano exibe uma notificação com `NotificationTitle` e `NotificationBody` e mantém o aplicativo em execução depois que sua activity termina. Nada inicia um processo que o sistema encerrou.

```yaml
apple:
  info:
    NSLocationWhenInUseUsageDescription: Shows where you are on the map.
    NSLocationUsageDescription: Shows where you are on the map.  # macOS
    NSMotionUsageDescription: Counts your reps.
    UIBackgroundModes: [location]                                # background streams
android:
  permissions: [ACCESS_COARSE_LOCATION, ACCESS_FINE_LOCATION, FOREGROUND_SERVICE, FOREGROUND_SERVICE_LOCATION]
```

O iOS e o watchOS fornecem localização e movimento, o macOS localização, o tvOS uma posição por vez e o Android ambos por meio dos provedores do próprio framework. O Linux obtém posições e fluxos do GeoClue 2 no barramento do sistema, cujo agente pergunta ao usuário quando a primeira solicitação do aplicativo começa; como não é possível consultar o GeoClue sem exibir um pedido, a permissão é lida como não solicitada até que o aplicativo a tenha solicitado naquela execução, e a localização em segundo plano não está disponível. O Windows os obtém do `Geolocator` do WinRT; a permissão é lida como negada enquanto a localização está desativada para o aplicativo, como concedida depois que o aplicativo a solicitou naquela execução e foi permitido, e caso contrário como não solicitada, e a localização em segundo plano também não está disponível ali. Um navegador seguro fornece posições de geolocalização e, em dispositivos móveis, leituras do acelerômetro, do giroscópio e do movimento combinado. Chame `cx.RequestPermission(core.PermissionMotion, done)` a partir de um handler de toque no Safari. O navegador relata a localização como indisponível sem `navigator.geolocation`, e o movimento como indisponível em desktops e para fluxos do magnetômetro.

## Condicionamento físico, regiões e movimento limitado

`cx.WatchSteps`, `cx.WatchActivity` e `cx.WatchPressure` retornam fluxos com escopo. Solicite `core.PermissionActivityRecognition` antes de passos/atividade, e antes da pressão na Apple. A Apple fornece os três por meio do Core Motion; o Android fornece contadores de passos e pressão, e relata a classificação de atividade como indisponível. As contagens pertencem à janela `Since` da amostra; janelas retomadas carregam `Gap`. A pressão está em pascals, com altitude relativa opcional em metros. Distâncias, andares e altitude ausentes têm `Valid` falso.

`cx.WatchGeofences` recebe `core.GeofenceOptions` com de um a vinte círculos `GeofenceRegion` distintos (coordenadas WGS 84 e raio em metros). Ele relata `GeofenceInside`, `GeofenceOutside` ou `GeofenceUnknown` por região. `Background` exige acesso e declarações de localização em segundo plano e a autorização Sempre da Apple; o Android também precisa de um título de notificação. Parar ou descartar remove seus registros; nenhuma inscrição sobrevive ao fim do processo.

`cx.RequestPreciseLocation("route", done)` solicita explicitamente a autorização de localização precisa e responde com um booleano, nunca com uma posição. Em `apple.info`, declare `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}`. O Android precisa das permissões coarse e fine. Uma resposta falsa pode deixar a localização aproximada autorizada.

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)` solicita um fluxo ao vivo finito. Ele precisa de `AccessMotion` e `AccessBackgroundMotion`. O iOS pode expirar sua concessão de execução antes. Aplicativos Android definem `android.background_motion: true` e declaram `FOREGROUND_SERVICE`; o serviço não persistente para em até três minutos, mesmo que a duração solicitada seja maior. A expiração da duração ou do SO relata `SensorTimedOut`. Parar/descartar encerra o provedor e a concessão; nada é gravado após o encerramento. Outros alvos relatam indisponível.

Testes headless alimentam `FeedSteps`, `FeedActivity`, `FeedPressure` e `FeedGeofence`, e definem `PreciseLocationAnswer` para solicitações de precisão. O comportamento físico de condicionamento físico, de despertar por região e em segundo plano suspenso ainda precisa de validação em dispositivo.
