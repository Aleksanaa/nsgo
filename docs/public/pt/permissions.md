---
title: Permissões
description: Verifique e peça as permissões do sistema, e abra suas configurações.
group: Recursos de plataforma
order: 76
---

## Verificar e pedir

`cx.PermissionStatus` verifica uma permissão sem perguntar; `cx.RequestPermission` mostra o pedido do sistema na primeira vez. Peça quando o usuário fizer algo que precise dela:

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()` as lista: microfone, câmera, contatos, calendários, lembretes, fotos, Bluetooth, biblioteca de mídia, rede local, localização, movimento e notificações, além de Acessibilidade, Gravação de Tela, Monitoramento de Entrada, Acesso Total ao Disco e Automação do macOS. Face ID e Touch ID são [biometria](accounts.md#biometria).

| Status | Significado |
| --- | --- |
| `PermissionNotAsked` | Um pedido mostrará o aviso |
| `PermissionGranted` | Permitido |
| `PermissionLimited` | Permitido em parte, como fotos selecionadas |
| `PermissionDenied` | Recusado; só as configurações mudam isso |
| `PermissionUnknown` | O sistema não informa |
| `PermissionNotGated` | Nada restringe, como no Linux |
| `PermissionUnavailable` | A plataforma não tem isso |

`Allowed()` é true para concedido, limitado e sem restrição.

## Descrições de uso

As plataformas Apple precisam de um motivo para cada permissão em `apple.info`, e o Android precisa de cada uma em `android.permissions`. Sem elas, um pedido responde indisponível:

```yaml
apple:
  info:
    NSMicrophoneUsageDescription: Records your voice notes.
    NSCameraUsageDescription: Scans the codes you point it at.
    NSContactsUsageDescription: Finds friends who already use the app.
    NSCalendarsFullAccessUsageDescription: Adds your bookings to your calendar.  # macOS 14 and iOS 17; NSCalendarsUsageDescription before
    NSRemindersFullAccessUsageDescription: Turns tasks into reminders.            # NSRemindersUsageDescription before
    NSPhotoLibraryUsageDescription: Imports photos from your library.
    NSBluetoothAlwaysUsageDescription: Finds your headphones.
    NSAppleMusicUsageDescription: Plays your library.                            # iOS
    NSLocalNetworkUsageDescription: Finds your computer to sync with.            # iOS, macOS 15
    NSAppleEventsUsageDescription: Reveals files in Finder.                      # macOS Automation
android:
  permissions:
    - RECORD_AUDIO
    - CAMERA
    - READ_CALENDAR
    - WRITE_CALENDAR
    - BLUETOOTH_CONNECT      # Android 12+; BLUETOOTH on Android 9–11
    - READ_MEDIA_AUDIO       # Android 13+; READ_EXTERNAL_STORAGE on Android 9–12
windows:
  device_capabilities: [microphone, webcam]  # what a store build's MSIX declares
```

Uma mensagem de catálogo com a mesma chave, como `NSCameraUsageDescription`, traduz o motivo ([localização](localization.md)).

Sob `nsgo dev`, o macOS pergunta em nome do seu terminal; compile o app para testar as permissões dele.

## A rede local

No iOS e macOS 15+, conexões na rede local falham até o usuário permiti-las, e o sistema não diz se perguntou. Peça `core.PermissionLocalNetwork` antes da primeira conexão:

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

Precisa de `NSLocalNetworkUsageDescription`.

## Abrir as configurações

`cx.OpenPermissionSettings` abre a página de configurações de uma permissão, para um usuário que recusou poder mudar de ideia.

## Guiar o usuário

No macOS, `desktop.GuidePermission` abre os Ajustes do Sistema e mostra um pequeno painel ao lado, com o app para o usuário arrastar para a lista. Termina quando a permissão é concedida ou o usuário o fecha:

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## Plataformas

Cada plataforma informa o que consegue. O Windows informa microfone, câmera e notificações; o Linux informa a maioria como sem restrição; a web informa microfone, câmera, notificações e localização; o Android informa o que `android.permissions` declara.

## Testes

Os testes respondem a partir de um modelo: defina `app.PermissionAnswers`, ou conceda com `app.GrantPermission`:

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

Em um alvo real, a plataforma responde até o teste definir uma resposta.
