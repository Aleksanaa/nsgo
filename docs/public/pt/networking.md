---
title: Rede
description: Acompanhe o estado da rede, carregue dados fora da goroutine principal, descubra serviços locais e baixe em segundo plano.
group: Recursos de plataforma
order: 68
---

`cx.Env().Network()` informa se o sistema tem uma rota utilizável (`Online`) e se considera essa rota tarifada ou cara (`Expensive`). Os bindings a acompanham como qualquer outro valor do ambiente. `cx.OnNetworkChange(func(core.Network))` chama o handler na goroutine do engine a cada mudança enquanto seu escopo existir. A rota do sistema não diz nada sobre se um servidor específico responde. Um alvo que não consegue relatar a conectividade assume online por padrão, e um custo desconhecido assume falso.

Defina `core.Environment{Network: &core.Network{Online: false}}` por meio de `nsgotest.Environment` ou `App.SetEnvironment` para testar o comportamento offline.

O próprio `net/http` do Go faz requisições em todos os alvos, com as configurações de TLS e proxy do sistema. Os signals pertencem à goroutine do engine, então uma resposta vinda de outra goroutine chega até eles por meio de `cx.Post`.

```go
go func() {
	resp, err := http.Get("https://api.example.com/items")
	if err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	defer resp.Body.Close()
	var items []Item
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	cx.Post(func() { list.Set(items) })
}()
```

`cx.Post` executa sua função na goroutine do grafo, onde os signals podem ser definidos. No Android, o manifesto pede a permissão de internet, e os downloads de imagens ficam em cache no disco.

`core.NewResource` faz o mesmo para um valor carregado a partir de uma fonte. Seu fetcher roda em uma goroutine própria e carrega novamente quando a fonte muda:

```go
items := core.NewResource(cx, func() (string, bool) { return query.Get(), query.Get() != "" },
	func(ctx context.Context, q string, _ core.ResourceInfo) ([]Item, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/items?q="+url.QueryEscape(q), nil)
		if err != nil {
			return nil, err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var list []Item
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			return nil, err
		}
		return list, nil
	})
```

`items.Get()`, `items.Err()` e `items.Loading()` são signals que os bindings acompanham. Uma nova consulta cancela, por meio de `ctx`, a requisição ainda em andamento, então uma resposta atrasada nunca substitui uma mais recente. `items.Refetch()` tenta novamente, mantendo a última lista enquanto carrega, e `items.Mutate` define um valor imediatamente para uma atualização otimista.

`core.Suspense` exibe um fallback enquanto os recursos que seu conteúdo lê carregam seu primeiro valor, então uma tela não precisa de um sinalizador de carregamento próprio:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

O conteúdo permanece montado, mas oculto, enquanto espera, então aparece imediatamente quando os valores chegam. Um refetch o mantém visível com o último valor.

## Descobrindo serviços locais

No macOS, iOS, Android, Windows e Linux, `cx.AdvertiseService` publica uma porta em escuta e atributos TXT. `cx.BrowseServices` relata serviços resolvidos com seu host, porta e atributos TXT. `Host` pode ser um nome de host DNS ou um endereço IP. Quando um serviço sai, o callback o recebe novamente com `Removed` definido. Verifique `cx.Env().CanDiscoverServices()` para o suporte da plataforma. Ambas as chamadas retornam uma função de parada e terminam quando seu escopo é descartado. Um erro da plataforma é relatado de forma assíncrona na goroutine do engine. O Linux usa o Avahi e relata um erro se o daemon não estiver disponível.

Para o Bonjour nas plataformas Apple, declare os tipos de serviço e explique o acesso à rede local no `nsgo.yaml`. O sistema gerencia o pedido de permissão e lembra a escolha do usuário.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

O Android usa `NsdManager`. O Android 12 e anteriores e o Android 13 antes do T Extensions 7 exigem `CHANGE_WIFI_MULTICAST_STATE` para a descoberta via Wi-Fi. Builds independentes declaram essa permissão. Se você incorporar o NSGo em um host Android, adicione-a ao manifesto do host para esses dispositivos. Os valores TXT anunciados devem ser UTF-8 válido em dispositivos sem a API de TXT bruto do Android (API 37 ou T Extensions 22). A navegação preserva os valores TXT brutos. Se um host Android tiver como alvo a API 37 ou superior, ele deve declarar e solicitar `ACCESS_LOCAL_NETWORK` no Android 17 ou posterior.

Use `nsgotest.LocalServices` para fornecer resultados de navegação em um teste headless.

## Downloads em segundo plano

Use `cx.Download` e `cx.OnDownloadUpdate` em aplicativos independentes de iOS e macOS, e no Android. Views Apple incorporadas não têm host de transferência. Aplicativos Android ativam `android.background_downloads: true` no `nsgo.yaml`. Inicie um download a partir de uma ação do usuário enquanto o aplicativo estiver visível. Use um destino absoluto com um diretório-pai existente em que o aplicativo possa escrever.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

A transferência usa GET e aceita cabeçalhos de requisição opcionais. Ela usa o repositório de confiança HTTPS normal, a menos que `CertificatePEM` fixe o certificado folha do servidor. A fixação também exige um nome de host correspondente e um certificado válido. Use a URL final, já que o serviço exige uma resposta bem-sucedida dessa URL.

Na Apple, um certificado autoassinado em um nome de host público precisa de uma exceção do App Transport Security para esse host em `apple.info`. A transferência ainda verifica a fixação exata do certificado, o nome de host e a validade. Uma conexão com um NAS local também precisa de um `NSLocalNetworkUsageDescription` explicando o acesso, e hosts não qualificados ou `.local` usam `NSAllowsLocalNetworking`. [Configurações de ATS da Apple](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

O serviço em primeiro plano do Android continua depois que a activity sai da tela. Ele publica uma notificação de progresso, sujeita à permissão de notificações do Android. O progresso usa contagens de bytes e define `Total` como -1 até ser conhecido. O sucesso substitui o destino de forma atômica. `task.Pause()` mantém o arquivo parcial, `task.Resume()` usa um intervalo HTTP quando o servidor fornece um validador, e `task.Cancel()` remove o arquivo parcial.

O iOS usa uma URLSession de segundo plano do sistema que continua as transferências enquanto o aplicativo está suspenso. O aplicativo reconecta sua sessão na inicialização e publica os arquivos antes de confirmar a conclusão em segundo plano. As transferências no macOS rodam no processo. As plataformas Apple usam dados nativos de retomada para downloads pausados e mantêm os metadados da requisição no armazenamento privado do aplicativo até que um resultado final seja salvo. Um servidor que não consegue retomar inicia a transferência novamente.

Registre `OnDownloadUpdate` novamente quando o aplicativo iniciar para ver as tarefas ativas e os resultados salvos. Use `p.Task.Forget()` após tratar um resultado final. O Android pode parar o serviço, por exemplo quando o tempo de transferência em primeiro plano expira. O aplicativo então recebe `DownloadInterrupted`. No Windows, Linux, tvOS, watchOS e na web, `Download` retorna `ErrDownloadUnavailable`.
