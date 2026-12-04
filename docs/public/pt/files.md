---
title: Arquivos e armazenamento
description: Escolha e salve fotos e arquivos, leia recursos incluídos, guarde configurações e dados, sincronize pela nuvem e guarde segredos.
group: Recursos de plataforma
order: 67
---

## Fotos e arquivos

`cx.PickImages` exibe o seletor de fotos do sistema e responde com `core.PickedFile`s, cujos bytes, nome, tipo e tamanho em pixels o aplicativo lê. `cx.TakePhoto` exibe a câmera onde a plataforma tem uma; `cx.Env().CanTakePhoto` diz se tem. No macOS, Windows e Linux, ele exibe a pré-visualização da câmera do leitor com um botão Tirar foto. `cx.ScanCode` abre uma pré-visualização da câmera e responde com o primeiro código que lê, um QR code a menos que `ScanOptions.Kinds` peça outros, ou nil quando o usuário o fecha; `cx.Env().CanScanCode` diz se a plataforma tem um leitor, em dispositivos macOS, iOS e Android com câmera, máquinas Windows com uma, desktops Linux com o portal Camera e o `pipewiresrc` do GStreamer, e navegadores com `getUserMedia` e `BarcodeDetector`. O macOS apresenta uma folha quando a janela solicitante está visível, o Windows e o Linux um modal sobre a janela, e a web uma sobreposição sobre a página. Coloque `NSCameraUsageDescription` em `apple.info` para macOS e iOS, e `CAMERA` em `android.permissions` para Android. Android, Windows e Linux leem todos os tipos exceto PDF417. Trate o texto do código como entrada não confiável.

No tvOS, `PickImages` responde sem imagens e `TakePhoto` retorna `core.ErrNoCamera`; o NSGo não fornece o seletor da Câmera de Continuidade.

Em testes, `nsgotest.App.PickImages`, `nsgotest.App.TakePhoto` e `nsgotest.App.ScanCode` recebem registros `nsgotest.ImagePick` para seleções e capturas e registros `nsgotest.CodeScan` para leituras, e respondem no lugar da interface do sistema. Os hooks funcionam em modo headless e sob os hosts suportados de `nsgo test -target`. `nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` dá uma câmera a um alvo que não tem.

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` seleciona arquivos de qualquer tipo, `cx.PickDirectories` seleciona pastas como um `fs.FS`, e `cx.SaveFile` salva um arquivo ou bytes pelo diálogo de salvar do sistema. Ambos os seletores recebem um `Title`, um rótulo `Button` e uma pasta `Start`, e `PickFilesOptions.TypesName` dá nome ao menu de tipos, para que um aplicativo possa exibi-los em seu próprio idioma; são dicas, que macOS, Windows e Linux seguem, o iOS apenas para `Start`, e o Android e a web de forma alguma. `cx.PickScreenColor` seleciona uma cor em qualquer lugar da tela onde `cx.Env().CanPickScreenColor()` é verdadeiro: macOS, Windows, Linux com o portal Screenshot da área de trabalho, e navegadores com `EyeDropper`.

Defina `core.SaveOptions.Start` como uma pasta absoluta existente para abrir o diálogo de salvar nela no macOS, Windows, Linux e iOS. Com uma dica vazia ou inutilizável, ou em outros alvos, o sistema escolhe a pasta.

Defina `core.SaveOptions.Accept` para validar o destino escolhido antes de escrever. Ele roda na goroutine do engine. Retornar um erro deixa o destino intacto. No macOS, no Windows e no seletor GTK em processo no Linux, o diálogo mostra o motivo e deixa o usuário escolher outro caminho. Cancelar após uma recusa relata `saved == false`, o caminho recusado e o erro. No Android e no portal da área de trabalho do Linux, uma recusa conclui o salvamento com esse resultado. O Android deixa o usuário escolher uma pasta e fornece uma URI de árvore com o nome de arquivo solicitado como seu parâmetro de consulta `name`. Ele cria o documento após a aprovação e relata a URI do novo documento em caso de sucesso. A plataforma abandona a escrita se a verificação não responder em cinco segundos. O iOS e o HarmonyOS relatam um erro para salvamentos que exigem uma verificação. A web não tem caminho de destino e usa seu fluxo de salvamento comum.

Em testes headless, `App.PickFiles`, `App.PickDirectories` e `App.SaveFile` recebem registros `nsgotest.FilePick`, `nsgotest.DirectoryPick` e `nsgotest.FileSave`. Os mesmos registros ficam em `app.FilePicks`, `app.DirectoryPicks` e `app.Saves`.

### Assets empacotados

Coloque arquivos no diretório `resources/` do aplicativo e use `cx.ReadAsset("asset:maps/level.bin", done)` para lê-los a partir de Go. O callback recebe `([]byte, error)` na goroutine do engine após a leitura e é descartado se seu dono deixar de existir ou rodar novamente. Use `errors.Is(err, core.ErrAssetNotFound)` para identificar arquivos ausentes. A leitura carrega o arquivo inteiro na memória.

## Armazenamento

`cx.Storage()` é o armazenamento chave-valor do aplicativo, mantido no dispositivo e compartilhado por todos os grafos do aplicativo. As leituras são síncronas, e uma leitura dentro de uma computação a inscreve nas mudanças; `SetItem` retorna um `core.StorageFullError` além da cota (`core.StorageQuota`, 5 MiB por padrão). É um arquivo simples que qualquer programa do usuário pode ler, então guarde tokens e senhas em [segredos](#segredos).

`cx.Store()` retorna o store subjacente, para um host que cria outra raiz com `core.RootOptions.Storage`, como um que roda um plugin em uma goroutine própria: ambas as raízes passam a compartilhar as entradas do aplicativo e o que é mantido no dispositivo. É o store inteiro, não a partição que `cx.ProvideStorage` dá ao código que o aplicativo não escreveu.

Um host que fornece sua própria persistência chama `core.NewStore(backend)` com um `core.StorageBackend`: `Load() (map[string]string, error)` carrega uma vez, e `Write(core.StorageChange)` recebe as mudanças em ordem. Faça um switch em `change.Op` (`core.StorageSet`, `core.StorageRemove`, `core.StorageClear`) e use `change.Key` e `change.Value`. Passe `nil` para um armazenamento mantido apenas em memória.

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()` lista as chaves, `RemoveItem` exclui uma e `Clear` esvazia o armazenamento. `cx.DataDir()` e `cx.CacheDir()` fornecem as pastas do aplicativo para arquivos grandes demais para o armazenamento chave-valor; `cx.LogsDir()` fornece o diretório da plataforma para arquivos de log, e um `Scope.ProvideStorage` dá a uma subárvore uma partição própria.

Um App Clip do iOS e seu aplicativo completo compartilham esses locais de dados e armazenamento quando `app_clip` e um `apple.app_group` explícito estão configurados; seus caches permanecem separados. Ativar o grupo não migra os dados existentes do sandbox. [Armazenamento do App Clip](building/integration.md#app-clips) cobre a configuração e a assinatura.

No HarmonyOS, operações de arquivo do Go como `os.ReadFile`, `os.WriteFile` e `os.Rename` funcionam nesses diretórios e em `os.TempDir()`. Caminhos relativos começam no diretório de arquivos. Locks consultivos de arquivo e links simbólicos não estão disponíveis.

### As pastas do usuário

`desktop.UserDir(cx, desktop.DownloadsDir)` retorna o caminho de uma das pastas do usuário: `DocumentsDir`, `DownloadsDir`, `DesktopDir`, `PicturesDir`, `MusicDir` ou `VideosDir`. Ele consulta o sistema a cada vez, então uma pasta que o usuário moveu é acompanhada: as pastas no diretório pessoal no macOS (`Movies` para vídeos), as pastas conhecidas no Windows, incluindo as do OneDrive, e os diretórios de usuário XDG no Linux. A pasta pode ainda não existir. Celulares, a web e o HarmonyOS não têm pastas desse tipo que um aplicativo alcance por caminho, nem o Linux para uma pasta que `user-dirs.dirs` omite: `UserDir` retorna `core.ErrUserDirUnavailable`, e o aplicativo pede ao usuário com `cx.PickDirectories` ou `cx.SaveFile`.

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

Os testes nunca recebem as pastas do usuário: cada uma é um diretório vazio dentro do diretório temporário do teste, e `nsgotest.UserDirs(map[core.StandardDir]string{…})` as fixa, com uma pasta omitida ficando indisponível.

### Relatórios de falha

Builds nativas de release mantêm rastros de falhas do Go em `cx.LogsDir()/crashes`. A Apple registra exceções Objective-C não capturadas, o Android registra exceções Java não capturadas e o Windows registra exceções SEH que chegam ao seu filtro de nível superior. Liste os relatórios pendentes na próxima inicialização com `cx.CrashReports()`. Cada relatório identifica a versão, a build e a plataforma que o produziram. Chame `Open()` para ler o texto de diagnóstico, feche o leitor e então chame `Acknowledge()` para excluir o relatório quando o aplicativo o tiver processado. Execute essas operações de arquivo em uma goroutine.

## Espaço em disco

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })` consulta de forma assíncrona o volume que contém `cx.DataDir()` e chama de volta na goroutine do engine. `Total` é a capacidade relatada pelo sistema, `Available` é o que o aplicativo pode usar para uma operação solicitada pelo usuário, e `Opportunistic` é o que ele pode usar para caches e pré-carregamento. Os três estão em bytes. `Available` inclui o espaço que o sistema recupera sob demanda onde ele relata esse número. Plataformas com um único número de espaço livre o retornam nos dois campos. Na web, `Total` é a cota de armazenamento estimada pelo navegador para a origem e `Available` é a parte não utilizada. Quando o serviço não está disponível, ele retorna `core.ErrDiskSpaceUnavailable`.

Builds da Apple exigem que `apple.privacy.accessed_apis` em `nsgo.yaml` declare `NSPrivacyAccessedAPICategoryDiskSpace`. Declare `E174.1` para verificar o espaço antes de escrever ou para liberar arquivos quando o espaço estiver baixo, com uma mudança que o usuário possa observar. Declare `85F4.1` para mostrar ao usuário o espaço disponível. O aplicativo deve seguir as restrições da Apple sobre o uso e o compartilhamento das leituras. Uma build sem a categoria retorna `core.ErrNotDeclared`. [Motivos aprovados pela Apple](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

Defina a resposta de um teste com `nsgotest.DiskSpace(space, err)`.

## Armazenamento em nuvem

O pacote `cloud` sincroniza pequenas entradas chave-valor (`cloud.Get`, `cloud.Set`, `cloud.Delete`, `cloud.Keys`) e arquivos maiores ou instantâneos de salvamento (`cloud.ReadFile`, `cloud.WriteFile`, `cloud.DeleteFile`, `cloud.ListFiles`) entre dispositivos: iCloud Key-Value Store e contêineres de documentos ubiquity no macOS e iOS, e Google Play Games Saved Games no Android.

Toda operação entrega seu callback na goroutine do engine e o ignora se `cx` tiver sido descartado. `cx.Env().CanUseCloudStorage()` informa se o armazenamento em nuvem está disponível; quando o usuário está desconectado, os entitlements estão ausentes ou a plataforma não tem backend de nuvem nativo (Windows, Linux e a web), toda chamada retorna `cloud.ErrUnavailable` e nunca descarta escritas silenciosamente.

```go
if cx.Env().CanUseCloudStorage() {
	cloud.WriteFile(cx, "saves/slot1.sav", saveBytes, func(err error) {
		if err != nil {
			status.Set(err.Error())
		}
	})
}

cloud.WatchChanges(cx, func(ev cloud.ChangeEvent) {
	reload(ev.Keys, ev.Files)
})

cloud.OnConflict(cx, func(c cloud.Conflict) {
	_ = c.Resolve(mergeSaves(c.Local, c.Remote))
})
```

`cloud.WatchChanges` e `cloud.OnConflict` entregam mudanças externas vindas de vários dispositivos e conflitos de versão na goroutine do engine e se limpam automaticamente quando `cx` é descartado. Ler um arquivo em conflito retorna um `*cloud.ConflictError` (que corresponde a `errors.Is(err, cloud.ErrConflict)`).

Para ativar os entitlements do iCloud da Apple em `nsgo build`, adicione uma seção `cloud:` (ou `icloud:`) ao `nsgo.yaml`:

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

O perfil de assinatura deve conceder as capacidades do iCloud que você solicita. No macOS, apenas builds da Mac App Store (`sign.macos_profile`) incluem o iCloud, já que o macOS o concede somente com um perfil de provisionamento; uma build Developer ID o deixa de fora com um aviso. No Android, o armazenamento em nuvem precisa do SDK do Play Games Services v2 no aplicativo e de um jogador conectado.

Em lojas de desktop como a Steam, o Steam Auto-Cloud sincroniza `cx.DataDir()` diretamente sem nenhum código extra — continue escrevendo arquivos de salvamento locais ali e deixe a Steam sincronizar o diretório.

Em testes, `nsgotest` dá a cada aplicativo um store de nuvem isolado em memória: alterne a disponibilidade com `nsgotest.CloudAvailable` ou `app.SetCloudAvailable`, simule atualizações externas vindas de vários dispositivos com `app.SimulateCloudChange` e teste a resolução de conflitos com `app.SimulateCloudConflict`.

## Segredos

`cx.Secrets()` é o store seguro do aplicativo, para refresh tokens, chaves de API e senhas: `Get`, `Set` e `Delete` de uma string por conta, que a plataforma protege. Uma conta ausente é lida como `("", false, nil)`, e onde a plataforma não tem store seguro, como na web, toda chamada retorna `core.ErrSecretsUnavailable`; o NSGo nunca recorre a um armazenamento simples. O sistema pode fazer uma chamada esperar, como faz um keychain que pergunta ao usuário, então faça essas chamadas fora da goroutine do engine e devolva o resultado com `cx.Post`.

```go
secrets := cx.Secrets()
go func() {
	token, ok, err := secrets.Get("refresh-token")
	cx.Post(func() {
		if err == nil && ok {
			login(token)
		}
	})
}()
```

| Plataforma | Onde um segredo é guardado |
| --- | --- |
| macOS | Uma senha genérica do keychain de login: `kSecAttrService` é o serviço, `kSecAttrAccount` a conta |
| iOS, tvOS, watchOS | Uma senha genérica do keychain, da mesma forma |
| Windows | Uma credencial genérica do Gerenciador de Credenciais cujo destino é `service/account`, com no máximo 2560 bytes |
| Linux | Um item do Secret Service (GNOME Keyring, KWallet) com os atributos `service` e `account`; indisponível onde a sessão não executa nenhum |
| Android | Criptografado com uma chave AES do Android Keystore, nos arquivos privados do aplicativo, fora dos backups; as leituras também recorrem a valores que o `expo-secure-store` criptografou em suas `SharedPreferences` `SecureStore` |
| Mini programas do WeChat | Armazenamento criptografado pela plataforma (`wx.setStorage` / `wx.getStorage` com `encrypt: true`, biblioteca base 2.21.3+); indisponível em bibliotecas base mais antigas |
| Web, outros mini programas | Indisponível (`core.ErrSecretsUnavailable`): os navegadores não têm um store de segredos do cliente protegido pelo SO (mantenha as sessões web em cookies `HttpOnly` definidos pelo servidor), e os mini programas do QQ, Alipay e Douyin não têm armazenamento criptografado |

O serviço é o ID do aplicativo (`core.App().ID`) por padrão. Um aplicativo que vem de outro framework mantém seus usuários conectados ao nomear os itens que esse framework escreveu: `Service` e, nas plataformas Apple, `AccessGroup` e `Accessible`. No Android, defina `Service` como o `keychainService` do `expo-secure-store` (`"key_v1"` por padrão) para ler valores que ele criptografou em `SharedPreferences`; escrever ou excluir limpa a entrada migrada. No iOS, `core.SecretAfterFirstUnlock` permite que um trabalho em segundo plano leia um item enquanto o telefone está bloqueado, e uma acessibilidade `ThisDeviceOnly` o mantém fora dos backups. No macOS, um `AccessGroup` move os itens para o keychain de proteção de dados, o que exige uma build assinada por uma equipe cujo entitlement `keychain-access-groups` lista o grupo, configurado em `macos.entitlements` no `nsgo.yaml` tanto para builds da Mac App Store quanto Developer ID.

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` mantém os segredos de um aplicativo em memória, em `App.Secrets`, e `nsgotest.Secrets` inicia um teste com alguns, para que um teste nunca toque o keychain da máquina.
