---
title: Integrazione con il sistema
description: Avvio al login, apertura di documenti e link, ricezione di condivisioni, anteprime QuickLook e App Clip.
group: Compilazione e rilascio
order: 32
---

## Avvio all'accesso

`desktop.SetLaunchAtLogin(cx, on)` registra l'app presso il meccanismo di accesso della piattaforma e `desktop.LaunchAtLogin(cx, done)` lo legge. Un MSIX compilato dallo strumento corrente include automaticamente un'attività di avvio disabilitata; abilitarla rispetta l'interruttore App all'avvio dell'utente e le politiche dell'amministratore. Le normali installazioni Windows e Linux mantengono la propria voce Run e la voce XDG autostart. macOS usa il servizio di accesso nativo dell'app nel bundle.

Flatpak interroga il portale Background, che può richiedere il consenso senza concedere accesso ai file di configurazione dell'host. Una lettura successiva attende la risposta nativa. Il portale non dispone di un'interrogazione di avvio di sola lettura: le letture Flatpak restituiscono solo l'ultima risposta confermata in questa esecuzione, falso prima che ve ne sia una, e non possono rilevare una modifica esterna all'app né recuperare l'impostazione all'esecuzione successiva.

Uno Snap impacchettato esternamente dichiara il nome del file di avvio automatico sulla propria app:

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo scrive quel nome file sotto `$SNAP_USER_DATA/.config/autostart`, che snapd avvia tramite il wrapper dell'app. `desktop.LaunchedAtLogin(cx)` distingue un avvio all'accesso prima che l'app venga costruita, inclusa l'attivazione di una StartupTask MSIX.

## Tipi di file

`file_types` registra i documenti aperti da un'app: dal Finder, dal Dock e da Apri con su macOS, da Apri con di Esplora file tramite l'installer Windows o l'MSIX su Windows, tramite la voce desktop dei pacchetti Debian, Arch, AppImage e Flatpak su Linux e tramite Apri in su iOS:

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # <id>.<first extension> by default; another's ID imports its type
    # icon: assets/Flow.icns       # macOS document icon; or a square PNG
    # role: viewer                 # editor by default
    # conforms: [public.json]      # public.data by default
    # mime: [application/json]     # existing MIME types; otherwise inferred on Linux
```

L'installer Windows aggiunge l'app ad Apri con senza sostituire l'app predefinita dell'utente e rimuove le proprie registrazioni in caso di aggiornamento e disinstallazione. Linux assegna i tipi MIME delle estensioni comuni da una tabella fissa e attribuisce a un'estensione sconosciuta del tipo proprio dell'app `application/x-<type id>` con una definizione shared-mime-info. `mime` indica invece tipi esistenti; ne ha bisogno un tipo importato la cui estensione manca nella tabella. L'esecuzione di un'AppImage non registra nulla: è uno strumento di integrazione desktop a installarne voce e definizioni.

L'app riceve i file con `desktop.OnOpenFiles`, incluso un avvio successivo su Windows o Linux mentre è in esecuzione e le aperture di documenti nelle scene iOS. I file che hanno avviato l'app attendono il primo gestore:

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

Su iOS, i documenti ordinari vengono importati in file temporanei di proprietà dell'app con i loro nomi originali. Le letture dei file provider sono coordinate fuori dal thread della UI e i loro ambiti di sicurezza terminano prima che il gestore venga eseguito. Sposta un file importato in `cx.DataDir()` per conservarlo; le modifiche riguardano la copia. iOS usa l'icona documento dell'app; `icon` si applica su macOS. Le App Clip e i pacchetti tvOS non registrano alcun tipo di documento. Le aperture di file restano separate da `OnOpenLinks`.

`desktop.AddRecentFile(cx, path)` registra un documento aperto dall'utente: nel menu del Dock e in File › Apri recenti su macOS, nella categoria Recenti della Jump List su Windows e nei file usati di recente del desktop su Linux. Una scelta raggiunge lo stesso gestore. `desktop.ClearRecentFiles` dimentica le registrazioni dell'app, mantenendo la cronologia di altre app per i file condivisi su Linux; Linux rispetta anche l'impostazione della cronologia di GTK.

`desktop.SetDockMenu(cx, items)` imposta azioni sull'icona dell'app: il menu del Dock di macOS, le attività della Jump List di Windows e la quicklist sul dock di Ubuntu, su Plasma e su Dash to Dock su Linux laddove le quicklist sono supportate. Linux richiede una voce desktop installata corrispondente all'`id` dell'app e mantiene sottomenu, separatori, voci selezionate e disabilitate. Il menu appartiene allo scope che lo ha impostato e l'ultimo chiamante tra le finestre dell'app lo sostituisce.

## Link

`url_schemes` assegna all'app propri link, come `myapp://settings`, che la aprono da un browser, da un'altra app, da `open`, `start` o `xdg-open`. Le app macOS, iOS e Android li registrano, così come l'installer Windows, il pacchetto MSIX e la voce desktop Linux inclusa nei pacchetti Debian, Arch, AppImage e Flatpak. La disinstallazione li rimuove.

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

L'app li riceve con `desktop.OnOpenLinks`, anche mentre è in esecuzione: su Windows e Linux un secondo avvio passa il proprio link all'app in esecuzione ed esce. Un link che ha avviato l'app attende il primo gestore. Chiunque può scrivere un link simile, e su Windows e Linux il gestore riceve qualsiasi URL con cui l'app viene avviata, quindi verifica lo schema e chiedi conferma all'utente prima che un link modifichi qualcosa:

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

Su iOS e Android, `mobile.OnOpenLinks` riceve i link all'avvio e mentre l'app è in esecuzione. Aprine uno con `xcrun simctl openurl booted myapp://settings` sul simulatore iOS oppure `adb shell am start -a android.intent.action.VIEW -d myapp://settings` su Android. `app.OpenLinks("myapp://settings")` ne consegna uno in un test.

Per gli universal link iOS, dichiara host HTTPS espliciti con `app_links: [links.example.com]`. Ciascun host è un nome DNS privo di schema, percorso, porta, indirizzo IP o carattere jolly; i nomi vengono convertiti in minuscolo e i duplicati vengono rifiutati. Lo strumento scrive `applinks:<host>` nell'entitlement Associated Domains dell'app completa, inclusa la firma gestita da Xcode; un profilo IPA deve autorizzarlo. Le App Clip mantengono le dichiarazioni separate `appclips:` provenienti da `app_clip.domains`.

Ogni host deve servire un file `apple-app-site-association` che nomini l'app completa all'indirizzo `https://<host>/.well-known/apple-app-site-association`; i soli metadati del pacchetto non possono autorizzare un universal link. I [requisiti di associazione di Apple](https://developer.apple.com/documentation/xcode/supporting-associated-domains) descrivono la configurazione del server. Le firme ad hoc del simulatore omettono gli entitlement riservati agli sviluppatori, quindi un test sul delegato non dimostra l'associazione del server.

Su iOS, `mobile.OpenedURL(cx)` tiene traccia dell'invocazione di App Clip, dell'universal link o dell'URL con schema personalizzato più recente, incluso il valore iniziale prima che venga montata la radice. La consegna con schema personalizzato raggiunge comunque `mobile.OnOpenLinks`; il valore dell'invocazione è aggiornato quando quel gestore viene eseguito. Le aperture di file restano in `OnOpenFiles` e non sostituiscono l'URL dell'invocazione. Il supporto per l'invocazione su Android/Web è tracciato separatamente nella issue #1475.

## Android App Links

`app_links` indica host HTTPS espliciti i cui link aprono l'app Android completa:

```yaml
app_links: [example.com, shop.example.com]
```

L'APK e l'App Bundle dichiarano un filtro `ACTION_VIEW` navigabile con `autoVerify` per ogni host. Usa host DNS privi di schema, percorso, porta, carattere jolly o indirizzo IP. Servi `https://<host>/.well-known/assetlinks.json` con l'ID pacchetto dell'app e l'impronta digitale del certificato di firma; Android verifica tale associazione prima di instradare i link all'app. Lo strumento non pubblica i file di associazione; la [guida alla verifica di Android](https://developer.android.com/training/app-links/verify-applinks) ne descrive la configurazione. Un host Android incorporato dichiara i propri intent filter e inoltra i link accettati alla propria `NsgoView`.

`mobile.OpenedURL(cx)` legge l'invocazione accettata prima del primo rendering della radice e cambia quando un altro link apre l'app in esecuzione. `mobile.OnOpenLinks` continua a ricevere ogni link accettato. Un'app web a pagina intera legge l'indirizzo corrente della propria pagina tramite `mobile.OpenedURL`, incluse la cronologia del browser e le modifiche all'hash; un'app montata all'interno di un'altra pagina non legge alcun indirizzo della pagina contenitore. Usa [`cx.AppURL`](../addresses.md) quando l'app scrive anche il proprio indirizzo.

## Condivisioni in ingresso su Android

Scegli i tipi MIME che l'app gestisce dal foglio di condivisione Android:

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

Le build APK e App Bundle registrano quei tipi sia per elementi singoli sia per elementi multipli. Registra [`mobile.OnShared`](../services.md#aprire-link-e-file) per ricevere ogni condivisione.

Per un'app web con indirizzi basati su percorso, imposta `web.base` sulla relativa directory di distribuzione (`/` o `/my-app/`) e configura il server di produzione affinché serva `index.html` per le rotte dell'applicazione. Il server di sviluppo fornisce già questo fallback per le richieste di navigazione HTML. Gli asset rimangono relativi a quel base HTML fisso quando un deep link viene ricaricato. Vedi [Indirizzi dell'applicazione](../addresses.md).

## Condivisioni in ingresso su iOS

Dichiara gli Uniform Type Identifier accettati dall'estensione di condivisione, posizionando i tipi URL e testo prima dei tipi di file più ampi:

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build` e `dev` impacchettano un'estensione di condivisione Go, `<id>.share`, insieme all'app. Xcode la firma e ne registra l'App Group per le esecuzioni su dispositivo. Per un IPA, abilita lo stesso App Group per `<id>` e `<id>.share`; `sign.profile` e `sign.share_profile` devono concederlo. App Clip, tvOS e watchOS non dispongono di un'estensione di condivisione.

L'estensione copia fino a 128 elementi e 512 MiB di file nell'App Group, quindi completa il foglio di condivisione. `mobile.OnShared` riceve tali batch mentre l'app è attiva o alla successiva apertura da parte dell'utente; essi sopravvivono alla chiusura dell'estensione e dell'app prima della consegna. iOS non fornisce alcuna API supportata che consenta a un'estensione di condivisione di portare in primo piano o avviare l'app contenitore. Questo passaggio non apre quindi automaticamente l'app.

## App Clip

Una App Clip è una piccola parte di un'app iOS che si avvia da un link, un codice o un tag NFC senza installare l'app. `app_clip` ne compila una nel pacchetto iOS, a partire da un proprio pacchetto `main` così da collegare solo ciò che mostra:

```yaml
app_clip:
  main: ./clip              # the clip's main package, the app's own by default
  domains: [example.com]    # whose links open it
  # name: Hello Clip        # "<name> Clip" by default
  # id: dev.example.hello.Clip  # <id>.Clip by default
  # minimum: "17.0"         # 16.0 by default; 17.0 allows 100 MB when only links open it
  # notifications: true     # ask for notifications for a day
  # location: true          # let the clip confirm where it was opened
```

La clip legge il link che l'ha aperta tramite `mobile.OpenedURL`, che cambia quando un altro link la riapre, e `mobile.IsAppClip` indica se il codice è in esecuzione come tale. Il sistema scarica una clip fino a 15 MB, oppure 100 MB da iOS 17 quando viene aperta soltanto dai link, e `build` rifiuta una clip più grande; una clip che collega `ui` occupa circa 11 MB. `dev -target ios_simulator -clip https://example.com/order?table=12` esegue la sola clip nel simulatore, aperta da quel link; `-target ios` la esegue su un iPhone e stampa il codice QR del link: aggiungi il link in Impostazioni > Sviluppatore > Esperienze locali, poi scansionalo con la fotocamera. Usa `-release` se i simboli di sviluppo spingono la clip oltre il limite di dimensione del QR. Apple firma le App Clip solo per i team dell'Apple Developer Program, non per i team personali.

`dev -target ios` e `build -run -target ios` mantengono anche la clip all'interno dell'app completa: Xcode la firma come target separato e la incorpora prima di firmare l'app. La firma automatica richiede un account di team a pagamento autenticato in Xcode, con provisioning sia per l'app sia per la clip. Per l'App Store, abilita App Clips per `<id>`, firma la clip con `sign.clip_profile` e servi il file `apple-app-site-association` dei domini. `examples/appclip` nel repository è una caffetteria la cui clip consente di ordinare al tavolo.

Per passare un ordine o altri dati locali all'app completa, imposta un gruppo esplicito accanto ad `app_clip`:

```yaml
apple:
  app_group: group.dev.example.hello
```

La clip e l'app completa condividono quindi `cx.DataDir()` e `cx.Storage()` nel container del gruppo. I file sotto la directory dei dati e le voci chiave-valore scritte dalla clip sono disponibili all'avvio dell'app completa; `cx.LogsDir()` segue quella directory, mentre ciascun bundle mantiene la propria cache. La firma Xcode richiede il gruppo per entrambi i target; quando usi i profili, abilita lo stesso gruppo per entrambi gli App ID e concedilo in `sign.profile` e `sign.clip_profile`. Una concessione mancante rifiuta la firma e un gruppo inaccessibile arresta l'avvio. Una directory dei dati esplicita di un host ha comunque la precedenza.

Senza `apple.app_group`, ogni bundle mantiene il proprio spazio di archiviazione in sandbox. Abilitare l'impostazione non migra i dati precedentemente salvati in tali sandbox e le app con soli widget mantengono la posizione di archiviazione esistente. Conserva i segreti condivisi nel portachiavi (keychain) anziché nell'archiviazione semplice. L'esempio della caffetteria salva l'ordine della clip e lo mostra nell'app completa.

Da un'azione esplicita dell'utente all'interno della clip, chiama `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)` per chiedere a StoreKit di consigliare la corrispondente app completa. `AppClipOverlayBottomRaised` lascia spazio per una barra inferiore. La funzione restituita chiude quella richiesta; anche la pulizia dello scope la chiude e una richiesta precedente non può chiuderne una più recente. Le chiamate al di fuori di un'App Clip iOS nativa non fanno nulla. L'App Store decide se può caricare e mostrare il suggerimento, quindi la chiamata non segnala né un'offerta mostrata né un'installazione. Mantieni utilizzabile l'attività della clip senza dover installare l'app completa. [Linee guida di Apple sull'overlay](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## Widget e Attività in tempo reale

`build` e `dev` compilano l'estensione che disegna i widget e le Attività in tempo reale dell'app nei pacchetti macOS e iOS utilizzando il compilatore Swift di Xcode, senza passaggi separati. Su iOS l'app e i suoi widget condividono un app group: `-run` su un iPhone fa sì che Xcode firmi entrambi e registri il gruppo; per un IPA, abilitalo sia per `<id>` sia per `<id>.widgets` e firma l'estensione con `sign.widgets_profile`. Gli APK e gli AAB autonomi per Android includono i provider App Widget e le risorse da `widgets`; il runtime Java precompilato disegna le loro timeline senza che le build dell'app necessitino di un SDK o di un compilatore Java. Android 16 mostra le Attività in tempo reale come Live Updates, che non richiedono alcuna estensione. [Widget](../widgets.md) e [Attività in tempo reale](../live-activities.md) illustrano configurazione e API.
