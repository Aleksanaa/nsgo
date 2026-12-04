---
title: Accesso e acquisti
description: Biometria, OAuth e Accedi con Apple, acquisti in-app e recensioni negli store.
group: Funzionalità di piattaforma
order: 71
---

## Biometria

`cx.BiometricAvailability` indica se sono registrati Face ID, Touch ID o un'impronta digitale del dispositivo; Android non dice quale tipo è registrato, quindi lì riporta un'impronta digitale quando ne è registrata una e altrimenti il volto quando il dispositivo ha l'hardware per il riconoscimento facciale. `cx.AuthenticateBiometric` chiede al sistema di confermare l'utente con una motivazione, che non deve essere vuota, e riporta successo, fallimento, annullamento o indisponibilità. Non sceglie un ripiego su codice di accesso per l'app.

```go
cx.BiometricAvailability(func(kind core.BiometricKind) {
	if kind != core.BiometricNone {
		cx.AuthenticateBiometric("Confirm deleting this account", func(result core.BiometricResult) {
			if result == core.BiometricSuccess {
				deleteAccount()
			}
		})
	}
})
```

Le app con Face ID dichiarano `NSFaceIDUsageDescription` sotto `apple.info`; le app Android elencano `USE_BIOMETRIC` sotto `android.permissions`.

## Accesso

`cx.AuthSession` fa accedere l'utente con un provider OAuth nella sessione di autenticazione del sistema anziché in una web view: `ASWebAuthenticationSession` su macOS, iOS e watchOS, una Custom Tab o il browser su Android, il browser predefinito su Windows, Linux e su un Mac senza schema, e un popup sul web. Sul web, la pagina di reindirizzamento invia il suo callback anche tramite un `BroadcastChannel` della stessa origine, così un accesso si completa quando la `Cross-Origin-Opener-Policy` del provider separa il popup dalla pagina. Un popup del genere risulta chiuso alla pagina, quindi chiudere un popup dopo che ha mostrato la pagina del provider termina la sessione come annullata solo dopo 5 minuti; dai alla sessione un pulsante di annullamento. L'app gestisce il protocollo: crea il verifier PKCE e lo state, costruisce l'URL di autorizzazione per il reindirizzamento che le viene fornito, e controlla il callback prima di scambiare il suo codice. Annullare non è fallire: `errors.Is(err, core.AuthCancelled)` indica che l'utente ha chiuso la sessione, o che l'ha terminata la funzione `cancel` restituita.

```go
verifier, challenge, state := newPKCE() // the app's own
cx.AuthSession(func(redirect string) string {
	q := url.Values{"client_id": {clientID(redirect)}, "redirect_uri": {redirect}, "response_type": {"code"}, "scope": {"openid email"},
		"state": {state}, "code_challenge": {challenge}, "code_challenge_method": {"S256"}}
	return "https://accounts.example.com/authorize?" + q.Encode()
}, core.AuthSessionOptions{Scheme: "com.example.app", Path: "/oauth2redirect", Timeout: 5 * time.Minute}, func(callback string, err error) {
	if errors.Is(err, core.AuthCancelled) {
		return
	}
	if err != nil {
		showError(err)
		return
	}
	u, _ := url.Parse(callback)
	if u.Query().Get("state") == state {
		exchangeCode(u.Query().Get("code"), verifier)
	}
})
```

Il reindirizzamento è `com.example.app:/oauth2redirect` dove è impostato uno schema (Windows, Linux e Android ne hanno bisogno in `url_schemes` di `nsgo.yaml` affinché il sistema operativo consegni il callback all'app in esecuzione; la sessione di sistema di macOS, iOS e watchOS lo intercetta senza quella dichiarazione), e `http://127.0.0.1:<port>/oauth2redirect` sul loopback dei desktop, quindi registrali entrambi presso il provider, spesso come client distinti. Lascia `Scheme` vuoto per il solo loopback, oppure impostalo su `https` con `Host` per il dominio associato dell'app, che iOS 17.4, macOS 14.4 e watchOS 10.4 intercettano. watchOS richiede uno schema o un dominio HTTPS associato; non ha un ripiego sul loopback, e resta valido il requisito minimo di watchOS 26 già esistente in NSGo. Una scheda del browser chiusa non dice nulla a una sessione loopback, quindi dalle un `Timeout` o un pulsante di annullamento. `Ephemeral` chiede a macOS, iOS e watchOS di non condividere i cookie del browser, e su Android richiede una Custom Tab privata dove il browser la supporta; non dare per scontato l'isolamento dei cookie su Android. tvOS e i mini programmi rispondono per ora `core.AuthUnavailable`.

Android consuma un callback corrispondente prima del normale `OnOpenLinks`, e tornare senza un callback termina la sessione come annullata. Il suo callback deve usare uno schema privato di proprietà dell'app; uno schema vuoto, un callback HTTPS o uno schema non dichiarato restituiscono `core.AuthUnavailable`, così come un runtime Android compilato prima delle sessioni di accesso.

Una sessione nel browser consuma solo il proprio link di callback corrispondente; i link non correlati o in ritardo raggiungono comunque `OnOpenLinks`. Avviare un'altra sessione nel browser per lo stesso URI di callback annulla quella precedente; URI distinti possono restare in attesa in finestre diverse.

Usa esattamente il reindirizzamento passato alla funzione dell'URL di autorizzazione. I reindirizzamenti web e loopback del desktop codificano i percorsi Unicode e risolvono i segmenti con punti prima che la funzione li riceva; un `Path` loopback è testo decodificato, quindi anche un `%` letterale viene sottoposto a escape.

I mini programmi usano invece `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)`. Il callback riceve una `core.MiniProgramCredential` con la sua `Platform` (`MiniProgramWeChat`, `MiniProgramQQ`, `MiniProgramDouyin` o `MiniProgramAlipay`) e un `Code` non vuoto e di breve durata. Invialo al tuo server per lo scambio del codice dell'host; tieni lì il segreto dell'app. Si tratta di `wx.login`/`qq.login`/`tt.login`, o dell'autorizzazione di base `auth_base` di Alipay, senza richiedere informazioni del profilo. Non apre un URL né esegue un costruttore di URL OAuth.

`cx.Env().CanSignInMiniProgram()` riporta la disponibilità dell'API dell'host. Gli altri target rispondono `core.MiniProgramSignInUnavailable`; il codice senza `core.AccessMiniProgramSignIn` riceve `AccessDenied`. Douyin chiede in modo silenzioso per impostazione predefinita: un host senza accesso restituisce `MiniProgramSignInNotSignedIn`, e `MiniProgramSignInOptions{Prompt: true}` consente la sua finestra di accesso con l'account dell'host. Chiudere quella finestra restituisce `MiniProgramSignInCancelled`. Un codice anonimo del dispositivo non conta mai come utente che ha effettuato l'accesso. I test impostano `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` e `app.MiniProgramSignIn`; `app.MiniProgramSignIns` registra le richieste.

Un'app le cui web view devono risultare con l'accesso già effettuato dall'utente altrove, come nel suo browser, scrive i cookie di quell'accesso con `cx.SetWebCookies`, inclusi quelli HttpOnly, che gli script della pagina non possono impostare, poi carica le pagine: done viene eseguito una volta che l'archivio li contiene. L'archivio è quello persistente condiviso da tutte le web view dell'app, quindi i cookie con un `Expires` sopravvivono all'app; le viste in incognito non li vedono, tranne su Android, che mantiene un solo archivio per app. HarmonyOS, il web, tvOS e watchOS rispondono `Unavailable`.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

Per rimuovere un cookie, scrivilo di nuovo con lo stesso nome, dominio e percorso e con `Expires` nel passato; una scadenza pari a zero crea un cookie di sessione. Attendi il callback prima di caricare una pagina che deve rilevare la rimozione.

Al contrario, `cx.WebCookies` elenca i cookie dell'archivio, inclusi quelli HttpOnly con il loro dominio, percorso, scadenza e flag, che `document.cookie` non può leggere, che sia visibile o meno una pagina del sito: un `core.WebCookieFilter` sceglie quelli che una richiesta a un `URL` invierebbe, o quelli di un `Domain` e di ogni host sottostante, e il filtro zero li sceglie tutti. Un'app che chiama il sito da Go con l'accesso dell'utente, o che mostra dove l'utente ha effettuato l'accesso, li legge in questo modo. `cx.ClearWebsiteData` disconnette l'utente da ogni sito: rimuove cookie, local e session storage, IndexedDB, service worker e cache dell'archivio, e done viene eseguito una volta che sono stati eliminati. Il `CookieManager` di Android risponde solo con i nomi e i valori che un URL invierebbe, quindi lì elenca solo un filtro `URL`, che riempie `Domain` con il suo host e lascia vuoti gli altri campi, mentre un filtro `Domain` o il filtro zero rispondono `Unavailable`; la pulizia lì lascia la cache HTTP. HarmonyOS, il web, tvOS e watchOS rispondono `Unavailable` a entrambi.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Accedi con Apple

`cx.SignInWithApple` mostra il foglio di sistema Accedi con Apple dal pulsante proprio dell'app su macOS, iOS e tvOS, dove `cx.Env().CanSignInWithApple()` è true. Risponde una volta con la credenziale, oppure con un errore: `core.AppleSignInCancelled` quando l'utente chiude il foglio, che non è un fallimento, altrimenti `AppleSignInFailed` o, sulle altre piattaforme, `AppleSignInUnavailable`. Apple fornisce l'email e il nome solo al primo accesso dell'utente all'app, quindi conservali in quel momento. `Nonce` entra nella richiesta come il suo SHA-256 in esadecimale minuscolo, contenuto nel claim `nonce` dell'identity token: il server calcola l'hash del nonce che ha dato all'app e confronta. `cx.AppleCredentialState` indica se l'utente l'ha revocata nel frattempo. Nei test headless, `app.AppleSignIn` riceve una `nsgotest.AppleSignInRequest` e fornisce la credenziale o l'errore.

```go
nonce := rand.Text() // also sent to the server, which checks the token's claim against its SHA-256
cx.SignInWithApple(core.AppleSignInOptions{FullName: true, Email: true, Nonce: nonce}, func(c core.AppleCredential, err error) {
	switch {
	case errors.Is(err, core.AppleSignInCancelled):
	case err != nil:
		showError(err)
	default:
		signInOnServer(c.IdentityToken, c.AuthorizationCode, nonce, c.GivenName, c.FamilyName, c.Email)
	}
})
cx.AppleCredentialState(savedUser, func(s core.AppleCredentialState, err error) {
	if err == nil && s == core.AppleCredentialRevoked {
		signOut()
	}
})
```

L'app deve essere firmata con l'entitlement Accedi con Apple, che `build` aggiunge quando `nsgo.yaml` lo richiede; senza di esso il foglio fallisce:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

Xcode registra la capability per le build su dispositivo da `nsgo dev`; un provisioning profile in `sign.profile` o `sign.macos_profile` deve provenire da un App ID con Accedi con Apple attivato. macOS la concede solo con un profilo, quindi un'immagine disco o un'esecuzione di `nsgo dev` su un Mac non possono effettuare l'accesso, e nemmeno il simulatore, le cui build non dichiarano alcun entitlement da sviluppatore.

## Acquisti in-app

`cx.Products`, `cx.Purchase` e le chiamate affini vendono tramite l'App Store su macOS, iOS e tvOS, dove `cx.Env().CanPurchase()` è true, in una build il cui `nsgo.yaml` richiede StoreKit:

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

Mostra i prezzi forniti dallo store, `DisplayPrice`, mai prezzi stabiliti dall'app: lo store fissa da sé i prezzi di ogni vetrina. Un acquisto risponde una volta, con la transazione o un errore: `core.PurchaseCancelled` quando l'utente chiude il foglio, `core.PurchasePending` mentre attende un'approvazione, come fa Chiedi di acquistare, e altrimenti `core.PurchaseFailed`, con il messaggio dello store, oppure `PurchasesUnavailable` altrove. Invia il `Signed` della transazione, il JWS dello store, al server dell'app per verificarlo, consegna ciò che è stato acquistato, poi concludila; lo store ripresenta all'app una transazione non conclusa a ogni avvio.

`cx.ManageSubscriptions` apre l'interfaccia di gestione degli abbonamenti di Apple (il foglio di sistema su iOS, la pagina degli abbonamenti dell'App Store su macOS e tvOS). `cx.RequestRefund` avvia una richiesta di rimborso per una transazione e risponde `core.RefundSuccess` o `core.RefundCancelled`.

```go
cx.OnPurchaseUpdate(func(t core.Transaction) { // renewals, approved purchases, other devices', refunds, and unfinished ones at launch
	verifyAndDeliver(t.Signed, func() { cx.FinishTransaction(t.ID, nil) })
})
cx.Products([]string{"com.example.pro.monthly"}, func(products []core.Product, err error) {
	if err == nil && len(products) > 0 {
		price.Set(products[0].DisplayPrice)
	}
})
cx.Purchase("com.example.pro.monthly", core.PurchaseOptions{AccountToken: userUUID}, func(t core.Transaction, err error) {
	switch {
	case errors.Is(err, core.PurchaseCancelled):
	case errors.Is(err, core.PurchasePending):
		showWaiting() // its transaction comes through OnPurchaseUpdate
	case err != nil:
		showError(err)
	default:
		verifyAndDeliver(t.Signed, func() { cx.FinishTransaction(t.ID, nil) })
	}
})
```

`FinishTransaction` restituisce `PurchaseNotFound` per una transazione già conclusa, inclusa una restituita da `CurrentEntitlements`; un articolo non consumabile concluso resta di proprietà dell'utente.

Registra `OnPurchaseUpdate` all'avvio dell'app: gli aggiornamenti che arrivano prima di qualsiasi handler attendono il primo. `cx.CurrentEntitlements` risponde con ciò che l'utente possiede ora, per sbloccarlo all'avvio, e un pulsante Ripristina acquisti chiama `cx.SyncPurchases`, che può chiedere all'utente di effettuare l'accesso. `AccountToken` è un UUID proprio dell'app che la transazione e le notifiche del server dell'App Store riportano. macOS vende solo in una build per il Mac App Store, e un App Clip non vende nulla; Android, watchOS, Windows, Linux, il web e i mini programmi rispondono per ora `PurchasesUnavailable`. Testa gli acquisti con `nsgotest`, i cui `Products`, `PurchaseAnswer`, `UpdatePurchase` e `UnfinishedTransactions` fanno le veci dello store. `app.PurchaseRequests` registra le operazioni dello store come valori `nsgotest.PurchaseRequest`.

## Recensioni sugli store

`cx.RequestReview()` richiede un invito a valutare l'app all'interno dell'app stessa dall'App Store su macOS e iOS, o da Google Play su Android. `cx.Env().CanRequestReview()` indica se il servizio è disponibile. Lo store decide se e quando mostrare l'invito e non riporta alcun risultato. Usa una build di sviluppo per testare l'invito di Apple. Le build TestFlight lo sopprimono.

I package Android standalone includono l'SDK Play Review, la sua activity di dialogo e la query di visibilità del Play Store; per compilarli non servono né l'Android SDK né un JDK. Un dispositivo senza un Play Store abilitato riporta il servizio come non disponibile. Testa un package pubblicato usando la [Condivisione interna delle app](https://developer.android.com/guide/playcore/in-app-review/test).

Quando incorpori NSGo, aggiungi `com.google.android.play:review:2.0.2` all'host Gradle. Nel manifest dell'host, aggiungi `<package android:name="com.android.vending" />` sotto `<queries>` così che l'app possa vedere il Play Store. Se l'host riduce il proprio codice, preserva le API Play Review e Tasks con le regole seguenti, poiché NSGo le carica per nome.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

Nei test, imposta `CanRequestReview` in `nsgotest.Environment` e controlla `nsgotest.App.ReviewRequests`.
