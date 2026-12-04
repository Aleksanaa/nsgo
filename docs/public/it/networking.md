---
title: Rete
description: Seguire lo stato della rete, caricare dati fuori dalla goroutine principale, scoprire servizi locali e scaricare in background.
group: Funzionalità di piattaforma
order: 68
---

`cx.Env().Network()` indica se il sistema ha un percorso utilizzabile (`Online`) e se considera quel percorso a consumo o costoso (`Expensive`). I binding lo seguono come qualsiasi altro valore dell'ambiente. `cx.OnNetworkChange(func(core.Network))` chiama l'handler sulla goroutine del motore a ogni modifica finché il suo scope è attivo. Il percorso del sistema non dice nulla sul fatto che un determinato server risponda. Un target che non sa riportare la connettività è considerato online per impostazione predefinita, e un costo sconosciuto vale false per impostazione predefinita.

Imposta `core.Environment{Network: &core.Network{Online: false}}` tramite `nsgotest.Environment` o `App.SetEnvironment` per testare il comportamento offline.

Il `net/http` di Go effettua richieste su ogni target, con le impostazioni TLS e proxy del sistema. I segnali appartengono alla goroutine del motore, quindi una risposta da un'altra goroutine li raggiunge tramite `cx.Post`.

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

`cx.Post` esegue la sua funzione sulla goroutine del grafo, dove i segnali possono essere impostati. Su Android il manifest richiede il permesso internet, e i download delle immagini vengono messi in cache su disco.

`core.NewResource` fa lo stesso per un valore caricato da una sorgente. Il suo fetcher viene eseguito su una goroutine propria e ricarica quando la sorgente cambia:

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

`items.Get()`, `items.Err()` e `items.Loading()` sono segnali che i binding seguono. Una nuova query annulla tramite `ctx` la richiesta ancora in corso, così una risposta in ritardo non sostituisce mai una più recente. `items.Refetch()` riprova, mantenendo l'ultima lista durante il caricamento, e `items.Mutate` imposta subito un valore per un aggiornamento ottimistico.

`core.Suspense` mostra un fallback mentre le risorse lette dal suo contenuto caricano il loro primo valore, così una schermata non ha bisogno di un proprio flag di caricamento:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

Il contenuto resta montato ma nascosto durante l'attesa, così compare subito quando arrivano i valori. Un nuovo caricamento lo mantiene visibile con l'ultimo valore.

## Scoprire servizi locali

Su macOS, iOS, Android, Windows e Linux, `cx.AdvertiseService` pubblica una porta in ascolto e degli attributi TXT. `cx.BrowseServices` riporta i servizi risolti con il loro host, la porta e gli attributi TXT. `Host` può essere un nome host DNS o un indirizzo IP. Quando un servizio se ne va, il callback lo riceve di nuovo con `Removed` impostato. Controlla `cx.Env().CanDiscoverServices()` per il supporto della piattaforma. Entrambe le chiamate restituiscono una funzione di arresto e terminano quando il loro scope viene eliminato. Un errore della piattaforma viene riportato in modo asincrono sulla goroutine del motore. Linux usa Avahi e riporta un errore se il demone non è disponibile.

Per Bonjour sulle piattaforme Apple, dichiara i tipi di servizio e spiega l'accesso alla rete locale in `nsgo.yaml`. Il sistema gestisce la richiesta di permesso e ricorda la scelta dell'utente.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android usa `NsdManager`. Android 12 e versioni precedenti, e Android 13 prima di T Extensions 7, richiedono `CHANGE_WIFI_MULTICAST_STATE` per la scoperta via Wi-Fi. Le build standalone dichiarano quel permesso. Se incorpori NSGo in un host Android, aggiungilo al manifest dell'host per quei dispositivi. I valori TXT pubblicizzati devono essere UTF-8 valido sui dispositivi senza l'API TXT grezza di Android (API 37 o T Extensions 22). La ricerca conserva i valori TXT grezzi. Se un host Android ha come target l'API 37 o superiore, deve dichiarare e richiedere `ACCESS_LOCAL_NETWORK` su Android 17 o versioni successive.

Usa `nsgotest.LocalServices` per fornire risultati di ricerca in un test headless.

## Download in background

Usa `cx.Download` e `cx.OnDownloadUpdate` nelle app standalone iOS e macOS, e su Android. Le viste Apple incorporate non hanno un host per i trasferimenti. Le app Android abilitano `android.background_downloads: true` in `nsgo.yaml`. Avvia un download da un'azione dell'utente mentre l'app è visibile. Usa una destinazione assoluta con una cartella genitore esistente in cui l'app può scrivere.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

Il trasferimento usa GET e accetta header di richiesta facoltativi. Usa il normale archivio di fiducia HTTPS, a meno che `CertificatePEM` non fissi il certificato foglia del server. Il pinning richiede anche un nome host corrispondente e un certificato valido. Usa l'URL finale, poiché il servizio richiede una risposta con esito positivo da quell'URL.

Su Apple, un certificato autofirmato su un nome host pubblico richiede un'eccezione App Transport Security per quell'host in `apple.info`. Il trasferimento controlla comunque il pin esatto del certificato, il nome host e la validità. Una connessione a un NAS locale richiede anche un `NSLocalNetworkUsageDescription` che spieghi l'accesso, e gli host non qualificati o `.local` usano `NSAllowsLocalNetworking`. [Le impostazioni ATS di Apple](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Il servizio in primo piano di Android continua dopo che l'activity lascia lo schermo. Pubblica una notifica di avanzamento, soggetta al permesso di notifica di Android. L'avanzamento usa conteggi in byte e imposta `Total` a -1 finché non è noto. Il completamento sostituisce la destinazione in modo atomico. `task.Pause()` conserva il file parziale, `task.Resume()` usa un intervallo HTTP quando il server fornisce un validatore, e `task.Cancel()` rimuove il file parziale.

iOS usa una URLSession di sistema in background che continua i trasferimenti mentre l'app è sospesa. L'app ricollega la sua sessione all'avvio e pubblica i file prima di confermare il completamento in background. Su macOS i trasferimenti vengono eseguiti nel processo. Le piattaforme Apple usano i dati di ripresa nativi per i download in pausa e conservano i metadati della richiesta nell'archivio privato dell'app finché non viene salvato un risultato definitivo. Con un server che non supporta la ripresa, il trasferimento riparte da capo.

Registra di nuovo `OnDownloadUpdate` all'avvio dell'app per vedere le attività in corso e i risultati salvati. Usa `p.Task.Forget()` dopo aver gestito un risultato definitivo. Android può arrestare il servizio, per esempio quando scade il tempo di trasferimento in primo piano. L'app riceve allora `DownloadInterrupted`. Su Windows, Linux, tvOS, watchOS e il web, `Download` restituisce `ErrDownloadUnavailable`.
