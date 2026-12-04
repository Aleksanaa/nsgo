---
title: Anmeldung und Käufe
description: Biometrie, OAuth und „Mit Apple anmelden“, In-App-Käufe und Store-Bewertungen.
group: Plattformfunktionen
order: 71
---

## Biometrie

`cx.BiometricAvailability` meldet, ob Face ID, Touch ID oder ein Fingerabdruck des Geräts eingerichtet ist; Android sagt nicht, welche Art eingerichtet ist, also meldet es dort einen Fingerabdruck, wenn einer eingerichtet ist, und andernfalls Gesicht, wenn das Gerät Gesichtserkennungs-Hardware hat. `cx.AuthenticateBiometric` bittet das System, den Benutzer mit einer Begründung zu bestätigen, die nicht leer sein darf, und meldet Erfolg, Fehlschlag, Abbruch oder Nichtverfügbarkeit. Es wählt für die App keinen Passcode als Ausweichlösung.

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

Face-ID-Apps deklarieren `NSFaceIDUsageDescription` unter `apple.info`; Android-Apps führen `USE_BIOMETRIC` unter `android.permissions` auf.

## Anmeldung

`cx.AuthSession` meldet den Benutzer bei einem OAuth-Anbieter in der Authentifizierungssitzung des Systems statt in einer Web-View an: `ASWebAuthenticationSession` unter macOS, iOS und watchOS, ein Custom Tab oder Browser unter Android, der Standardbrowser unter Windows, Linux und auf einem Mac ohne Schema sowie ein Popup im Web. Im Web sendet die Weiterleitungsseite ihren Callback außerdem über einen `BroadcastChannel` desselben Origins, sodass eine Anmeldung abgeschlossen wird, wenn die `Cross-Origin-Opener-Policy` des Anbieters das Popup von der Seite trennt. Ein solches Popup erscheint der Seite als geschlossen, sodass das Schließen eines Popups, nachdem es die Seite des Anbieters gezeigt hat, die Sitzung erst nach 5 Minuten als abgebrochen beendet; geben Sie der Sitzung einen Abbrechen-Button. Die App behält das Protokoll: Sie erzeugt den PKCE-Verifier und den State, baut die Autorisierungs-URL für die Weiterleitung, die sie erhält, und prüft den Callback, bevor sie seinen Code eintauscht. Abbrechen ist kein Fehlschlag: `errors.Is(err, core.AuthCancelled)` erkennt, dass der Benutzer die Sitzung geschlossen hat oder das zurückgegebene `cancel` sie beendet hat.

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

Die Weiterleitung ist `com.example.app:/oauth2redirect`, wo ein Schema gesetzt ist (Windows, Linux und Android benötigen es in den `url_schemes` von `nsgo.yaml`, damit das Betriebssystem den Callback an die laufende App übergibt; die Systemsitzung von macOS, iOS und watchOS fängt ihn ohne diese Deklaration ab), und `http://127.0.0.1:<port>/oauth2redirect` über den Loopback der Desktops, also registrieren Sie beide beim Anbieter, oft als eigene Clients. Lassen Sie `Scheme` leer für ausschließlich Loopback oder setzen Sie es auf `https` mit `Host` für die zugeordnete Domain der App, die iOS 17.4, macOS 14.4 und watchOS 10.4 abfangen. watchOS verlangt ein Schema oder eine zugeordnete HTTPS-Domain; es hat keinen Loopback als Ausweichlösung, und das bestehende Minimum von watchOS 26 für NSGo gilt weiterhin. Ein geschlossener Browser-Tab teilt einer Loopback-Sitzung nichts mit, also geben Sie ihr ein `Timeout` oder einen Abbrechen-Button. `Ephemeral` bittet macOS, iOS und watchOS, die Cookies des Browsers nicht zu teilen, und fordert unter Android einen privaten Custom Tab an, wo der Browser einen unterstützt; gehen Sie unter Android nicht von einer Cookie-Isolation aus. tvOS und Miniprogramme antworten vorerst mit `core.AuthUnavailable`.

Android verbraucht einen passenden Callback vor dem gewöhnlichen `OnOpenLinks`, und eine Rückkehr ohne Callback beendet die Sitzung als abgebrochen. Sein Callback muss ein privates Schema verwenden, das der App gehört; ein leeres Schema, ein HTTPS-Callback oder ein nicht deklariertes Schema gibt `core.AuthUnavailable` zurück, ebenso eine Android-Laufzeit, die vor den Anmeldesitzungen gebaut wurde.

Eine Browsersitzung verbraucht nur ihren passenden Callback-Link; nicht zugehörige und verspätete Links erreichen weiterhin `OnOpenLinks`. Das Starten einer weiteren Browsersitzung für dieselbe Callback-URI bricht die frühere ab; unterschiedliche URIs können in verschiedenen Fenstern warten.

Verwenden Sie genau die Weiterleitung, die an die Funktion für die Autorisierungs-URL übergeben wird. Web- und Desktop-Loopback-Weiterleitungen kodieren Unicode-Pfade und lösen Punktsegmente auf, bevor die Funktion sie erhält; ein Loopback-`Path` ist dekodierter Text, sodass auch ein literales `%` maskiert wird.

Miniprogramme verwenden stattdessen `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)`. Der Callback erhält ein `core.MiniProgramCredential` mit seiner `Platform` (`MiniProgramWeChat`, `MiniProgramQQ`, `MiniProgramDouyin` oder `MiniProgramAlipay`) und einem nicht leeren, kurzlebigen `Code`. Senden Sie ihn an Ihren Server für den Code-Austausch des Hosts; bewahren Sie das App-Geheimnis dort auf. Das ist `wx.login`/`qq.login`/`tt.login` oder Alipays grundlegende `auth_base`-Autorisierung, ohne Profilinformationen anzufordern. Es öffnet keine URL und führt keinen OAuth-URL-Builder aus.

`cx.Env().CanSignInMiniProgram()` meldet die Verfügbarkeit der Host-API. Andere Ziele antworten mit `core.MiniProgramSignInUnavailable`; Code ohne `core.AccessMiniProgramSignIn` erhält `AccessDenied`. Douyin fragt standardmäßig still: Ein nicht angemeldeter Host gibt `MiniProgramSignInNotSignedIn` zurück, und `MiniProgramSignInOptions{Prompt: true}` erlaubt sein Anmeldefenster für das Host-Konto. Das Schließen dieses Fensters gibt `MiniProgramSignInCancelled` zurück. Ein anonymer Gerätecode zählt nie als angemeldeter Benutzer. Tests setzen `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` und `app.MiniProgramSignIn`; `app.MiniProgramSignIns` zeichnet Anfragen auf.

Eine App, deren Web-Views so angemeldet sein sollen, wie der Benutzer es anderswo bereits ist, etwa in seinem eigenen Browser, schreibt die Cookies dieser Anmeldung mit `cx.SetWebCookies`, einschließlich HttpOnly-Cookies, die Seitenskripte nicht setzen können, und lädt dann die Seiten: done läuft, sobald der Speicher sie enthält. Der Speicher ist der persistente, den jede Web-View der App teilt, sodass Cookies mit einem `Expires` die App überdauern; Inkognito-Views sehen sie nicht, außer unter Android, das einen Speicher pro App hält. HarmonyOS, das Web, tvOS und watchOS antworten mit `Unavailable`.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

Um ein Cookie zu entfernen, schreiben Sie es erneut mit demselben Namen, derselben Domain und demselben Pfad und einem `Expires` in der Vergangenheit; ein Ablaufdatum von null ergibt ein Sitzungscookie. Warten Sie auf den Callback, bevor Sie eine Seite laden, die die Entfernung bemerken soll.

Umgekehrt listet `cx.WebCookies` die Cookies des Speichers auf, einschließlich HttpOnly-Cookies und ihrer Domain, ihres Pfads, ihres Ablaufdatums und ihrer Flags, die `document.cookie` nicht lesen kann, unabhängig davon, ob eine Seite der Website angezeigt wird: Ein `core.WebCookieFilter` wählt diejenigen aus, die eine Anfrage an eine `URL` senden würde, oder die einer `Domain` und jedes Hosts darunter, und der Nullfilter alle. Eine App, die die Website aus Go mit der Anmeldung des Benutzers aufruft oder anzeigt, wo der Benutzer angemeldet ist, liest sie auf diese Weise. `cx.ClearWebsiteData` meldet den Benutzer von jeder Website ab: Es entfernt die Cookies des Speichers, Local und Session Storage, IndexedDB, Service Worker und Caches, und done läuft, sobald sie weg sind. Androids `CookieManager` antwortet nur mit den Namen und Werten, die eine URL senden würde, sodass dort nur ein `URL`-Filter auflistet, wobei `Domain` mit seinem Host gefüllt wird und die anderen Felder leer bleiben, und ein `Domain`-Filter oder der Nullfilter mit `Unavailable` antwortet; das Löschen lässt dort den HTTP-Cache bestehen. HarmonyOS, das Web, tvOS und watchOS antworten auf beides mit `Unavailable`.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Mit Apple anmelden

`cx.SignInWithApple` zeigt das Sheet „Mit Apple anmelden“ des Systems über den eigenen Button der App unter macOS, iOS und tvOS, wo `cx.Env().CanSignInWithApple()` true ist. Es antwortet einmal mit den Anmeldedaten oder mit einem Fehler: `core.AppleSignInCancelled`, wenn der Benutzer das Sheet schließt, was kein Fehlschlag ist, sonst `AppleSignInFailed` oder, auf anderen Plattformen, `AppleSignInUnavailable`. Apple liefert die E-Mail-Adresse und den Namen nur bei der ersten Anmeldung des Benutzers bei der App, also bewahren Sie sie dann auf. `Nonce` geht als SHA-256 in hexadezimaler Kleinschreibung in die Anfrage ein, die der `nonce`-Claim des Identitätstokens enthält: Der Server hasht die Nonce, die er der App gegeben hat, und vergleicht. `cx.AppleCredentialState` sagt, ob der Benutzer die Anmeldedaten inzwischen widerrufen hat. In Headless-Tests erhält `app.AppleSignIn` eine `nsgotest.AppleSignInRequest` und liefert die Anmeldedaten oder den Fehler.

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

Die App muss mit dem Entitlement „Sign in with Apple“ signiert sein, das `build` hinzufügt, wenn `nsgo.yaml` danach fragt; ohne es schlägt das Sheet fehl:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

Xcode registriert die Fähigkeit für Geräte-Builds aus `nsgo dev`; ein Provisioning-Profil in `sign.profile` oder `sign.macos_profile` muss von einer App-ID stammen, bei der „Sign in with Apple“ aktiviert ist. macOS gewährt es nur mit einem Profil, sodass sich ein Disk-Image oder ein `nsgo dev`-Lauf auf einem Mac nicht anmelden kann, ebenso wenig wie der Simulator, dessen Builds kein Entwickler-Entitlement beanspruchen.

## In-App-Käufe

`cx.Products`, `cx.Purchase` und die Aufrufe daneben verkaufen über den App Store unter macOS, iOS und tvOS, wo `cx.Env().CanPurchase()` true ist, in einem Build, dessen `nsgo.yaml` nach StoreKit fragt:

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

Zeigen Sie die Preise, die der Store liefert, `DisplayPrice`, niemals eigene Preise der App: Der Store legt die Preise für jede Storefront selbst fest. Ein Kauf antwortet einmal, mit der Transaktion oder einem Fehler: `core.PurchaseCancelled`, wenn der Benutzer das Sheet schließt, `core.PurchasePending`, während er auf eine Genehmigung wartet, wie bei „Kaufanfrage“, und andernfalls `core.PurchaseFailed` mit den Worten des Stores oder anderswo `PurchasesUnavailable`. Senden Sie `Signed` der Transaktion, das JWS des Stores, zur Prüfung an den Server der App, liefern Sie aus, was gekauft wurde, und schließen Sie sie dann ab; der Store übergibt eine nicht abgeschlossene Transaktion bei jedem Start erneut an die App.

`cx.ManageSubscriptions` öffnet Apples Oberfläche zur Abo-Verwaltung (das System-Sheet unter iOS, die Abo-Seite des App Store unter macOS und tvOS). `cx.RequestRefund` startet eine Rückerstattungsanfrage für eine Transaktion und antwortet mit `core.RefundSuccess` oder `core.RefundCancelled`.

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

`FinishTransaction` gibt `PurchaseNotFound` für eine bereits abgeschlossene Transaktion zurück, einschließlich einer, die von `CurrentEntitlements` zurückgegeben wurde; ein abgeschlossener nicht verbrauchbarer Artikel bleibt im Besitz.

Registrieren Sie `OnPurchaseUpdate` beim Start der App: Aktualisierungen, die vor einem Handler eintreffen, warten auf den ersten. `cx.CurrentEntitlements` beantwortet, was der Benutzer jetzt besitzt, um es beim Start freizuschalten, und ein Button „Käufe wiederherstellen“ ruft `cx.SyncPurchases` auf, das den Benutzer möglicherweise zur Anmeldung auffordert. `AccountToken` ist eine eigene UUID der App, die die Transaktion und die Server-Benachrichtigungen des App Store mitführen. macOS verkauft nur in einem Mac-App-Store-Build, und ein App Clip verkauft nichts; Android, watchOS, Windows, Linux, das Web und Miniprogramme antworten vorerst mit `PurchasesUnavailable`. Testen Sie Käufe mit `nsgotest`, dessen `Products`, `PurchaseAnswer`, `UpdatePurchase` und `UnfinishedTransactions` den Store vertreten. `app.PurchaseRequests` zeichnet Store-Operationen als `nsgotest.PurchaseRequest`-Werte auf.

## Store-Bewertungen

`cx.RequestReview()` fordert eine Bewertungsaufforderung in der App an, vom App Store unter macOS und iOS oder von Google Play unter Android. `cx.Env().CanRequestReview()` meldet, ob der Dienst verfügbar ist. Der Store entscheidet, ob und wann die Aufforderung angezeigt wird, und meldet kein Ergebnis. Verwenden Sie einen Entwicklungs-Build, um die Apple-Aufforderung zu testen. TestFlight-Builds unterdrücken sie.

Eigenständige Android-Pakete enthalten das Play Review SDK, seine Dialog-Activity und die Sichtbarkeitsabfrage für den Play Store; zum Bauen werden weder Android SDK noch JDK benötigt. Ein Gerät ohne aktivierten Play Store meldet den Dienst als nicht verfügbar. Testen Sie ein veröffentlichtes Paket mit [Internal App Sharing](https://developer.android.com/guide/playcore/in-app-review/test).

Wenn Sie NSGo einbetten, fügen Sie `com.google.android.play:review:2.0.2` dem Gradle-Host hinzu. Fügen Sie im Manifest des Hosts `<package android:name="com.android.vending" />` unter `<queries>` hinzu, damit die App den Play Store sehen kann. Wenn der Host seinen Code verkleinert, bewahren Sie die Play-Review- und Tasks-APIs mit den folgenden Regeln, da NSGo sie über ihren Namen lädt.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

In Tests setzen Sie `CanRequestReview` in `nsgotest.Environment` und prüfen `nsgotest.App.ReviewRequests`.
