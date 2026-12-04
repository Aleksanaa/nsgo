---
title: Connexion et achats
description: Biométrie, OAuth et Se connecter avec Apple, achats intégrés et avis sur la boutique.
group: Fonctionnalités plateforme
order: 71
---

## Biométrie

`cx.BiometricAvailability` indique si Face ID, Touch ID ou une empreinte digitale de l’appareil est enregistré ; Android ne précise pas quel type est enregistré, de sorte qu’il y signale une empreinte digitale lorsqu’une est enregistrée, et sinon le visage lorsque l’appareil dispose du matériel de reconnaissance faciale. `cx.AuthenticateBiometric` demande au système de confirmer l’utilisateur avec une raison, qui ne doit pas être vide, et signale un succès, un échec, une annulation ou une indisponibilité. Il ne choisit pas de repli par code d’accès pour l’application.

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

Les applications utilisant Face ID déclarent `NSFaceIDUsageDescription` sous `apple.info` ; les applications Android listent `USE_BIOMETRIC` sous `android.permissions`.

## Connexion

`cx.AuthSession` connecte l’utilisateur auprès d’un fournisseur OAuth dans la session d’authentification du système plutôt que dans une vue web : `ASWebAuthenticationSession` sur macOS, iOS et watchOS, un Custom Tab ou le navigateur sur Android, le navigateur par défaut sur Windows, Linux et un Mac sans schéma, et une fenêtre contextuelle sur le web. Sur le web, la page de redirection envoie aussi son rappel sur un `BroadcastChannel` de même origine, de sorte qu’une connexion aboutit lorsque la `Cross-Origin-Opener-Policy` du fournisseur coupe la fenêtre contextuelle de la page. Une telle fenêtre contextuelle apparaît fermée à la page, de sorte que fermer une fenêtre contextuelle après qu’elle a affiché la page du fournisseur ne termine la session par une annulation qu’au bout de 5 minutes ; donnez à la session un bouton d’annulation. L’application conserve le protocole : elle crée le vérificateur PKCE et l’état, construit l’URL d’autorisation pour la redirection qui lui est donnée, et vérifie le rappel avant d’échanger son code. Annuler n’est pas échouer : `errors.Is(err, core.AuthCancelled)` signale que l’utilisateur a fermé la session, ou que l’`cancel` renvoyée l’a terminée.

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

La redirection est `com.example.app:/oauth2redirect` lorsqu’un schéma est défini (Windows, Linux et Android en ont besoin dans les `url_schemes` de `nsgo.yaml` pour que le système d’exploitation remette le rappel à l’application en cours d’exécution ; la session système de macOS, d’iOS et de watchOS l’intercepte sans cette déclaration), et `http://127.0.0.1:<port>/oauth2redirect` sur la boucle locale des ordinateurs de bureau : enregistrez donc les deux auprès du fournisseur, souvent comme clients distincts. Laissez `Scheme` vide pour la boucle locale seule, ou définissez-le à `https` avec `Host` pour le domaine associé de l’application, qu’interceptent iOS 17.4, macOS 14.4 et watchOS 10.4. watchOS exige un schéma ou un domaine HTTPS associé ; il n’a pas de repli sur la boucle locale, et le minimum existant de NSGo, watchOS 26, s’applique toujours. Un onglet de navigateur fermé n’apprend rien à une session en boucle locale : donnez-lui donc un `Timeout` ou un bouton d’annulation. `Ephemeral` demande à macOS, iOS et watchOS de ne pas partager les cookies du navigateur, et demande un Custom Tab privé sur Android lorsque le navigateur en prend un en charge ; ne présumez pas d’une isolation des cookies sur Android. tvOS et les mini-programmes répondent `core.AuthUnavailable` pour l’instant.

Android consomme un rappel correspondant avant les `OnOpenLinks` ordinaires, et un retour sans rappel termine la session par une annulation. Son rappel doit utiliser un schéma privé appartenant à l’application ; un schéma vide, un rappel HTTPS ou un schéma non déclaré renvoie `core.AuthUnavailable`, tout comme un runtime Android construit avant les sessions de connexion.

Une session de navigateur ne consomme que son lien de rappel correspondant ; les liens sans rapport et tardifs atteignent toujours `OnOpenLinks`. Démarrer une autre session de navigateur pour le même URI de rappel annule la précédente ; des URI distincts peuvent attendre dans des fenêtres différentes.

Utilisez exactement la redirection passée à la fonction de construction de l’URL d’autorisation. Les redirections web et en boucle locale sur ordinateur de bureau encodent les chemins Unicode et résolvent les segments de points avant que la fonction ne les reçoive ; un `Path` en boucle locale est du texte décodé, de sorte qu’un `%` littéral est lui aussi échappé.

Les mini-programmes utilisent plutôt `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)`. Le rappel reçoit un `core.MiniProgramCredential` avec sa `Platform` (`MiniProgramWeChat`, `MiniProgramQQ`, `MiniProgramDouyin` ou `MiniProgramAlipay`) et un `Code` non vide et de courte durée. Envoyez-le à votre serveur pour l’échange de code de l’hôte ; gardez-y le secret de l’application. Il s’agit de `wx.login`/`qq.login`/`tt.login`, ou de l’autorisation de base `auth_base` d’Alipay, sans demander d’informations de profil. Il n’ouvre aucune URL et n’exécute aucun constructeur d’URL OAuth.

`cx.Env().CanSignInMiniProgram()` indique la disponibilité de l’API de l’hôte. Les autres cibles répondent `core.MiniProgramSignInUnavailable` ; le code sans `core.AccessMiniProgramSignIn` reçoit `AccessDenied`. Douyin interroge silencieusement par défaut : un hôte non connecté renvoie `MiniProgramSignInNotSignedIn`, et `MiniProgramSignInOptions{Prompt: true}` autorise sa fenêtre de connexion au compte de l’hôte. Fermer cette fenêtre renvoie `MiniProgramSignInCancelled`. Un code d’appareil anonyme ne compte jamais comme un utilisateur connecté. Les tests définissent `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` et `app.MiniProgramSignIn` ; `app.MiniProgramSignIns` enregistre les demandes.

Une application dont les vues web doivent être connectées comme l’utilisateur l’est déjà ailleurs, par exemple dans son propre navigateur, écrit les cookies de cette connexion avec `cx.SetWebCookies`, y compris les cookies HttpOnly, que les scripts de page ne peuvent pas définir, puis charge les pages : done s’exécute une fois que le magasin les contient. Le magasin est le magasin persistant que partagent toutes les vues web de l’application, de sorte que les cookies dotés d’un `Expires` survivent à l’application ; les vues en navigation privée ne les voient pas, sauf sur Android, qui conserve un seul magasin par application. HarmonyOS, le web, tvOS et watchOS répondent `Unavailable`.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

Pour supprimer un cookie, écrivez-le à nouveau avec le même nom, le même domaine et le même chemin et un `Expires` dans le passé ; une expiration nulle crée un cookie de session. Attendez le rappel avant de charger une page qui doit constater la suppression.

En sens inverse, `cx.WebCookies` liste les cookies du magasin, y compris les cookies HttpOnly ainsi que leur domaine, leur chemin, leur expiration et leurs attributs, que `document.cookie` ne peut pas lire, qu’une page du site soit affichée ou non : un `core.WebCookieFilter` sélectionne ceux qu’enverrait une requête vers une `URL`, ou ceux d’un `Domain` et de chaque hôte en dessous, et le filtre vide les sélectionne tous. Une application qui appelle le site depuis Go avec la connexion de l’utilisateur, ou qui montre où l’utilisateur est connecté, les lit ainsi. `cx.ClearWebsiteData` déconnecte l’utilisateur de tous les sites : il supprime les cookies du magasin, le stockage local et de session, IndexedDB, les service workers et les caches, et done s’exécute une fois qu’ils ont disparu. Le `CookieManager` d’Android ne répond que les noms et valeurs qu’enverrait une URL, de sorte que là, seul un filtre `URL` liste des cookies, en remplissant `Domain` avec son hôte et en laissant les autres champs vides, et qu’un filtre `Domain` ou le filtre vide répond `Unavailable` ; l’effacement y laisse le cache HTTP. HarmonyOS, le web, tvOS et watchOS répondent `Unavailable` aux deux.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Se connecter avec Apple

`cx.SignInWithApple` affiche la feuille système Se connecter avec Apple depuis le bouton propre à l’application sur macOS, iOS et tvOS, là où `cx.Env().CanSignInWithApple()` est vrai. Il répond une seule fois avec l’identifiant, ou avec une erreur : `core.AppleSignInCancelled` lorsque l’utilisateur ferme la feuille, ce qui n’est pas un échec, sinon `AppleSignInFailed` ou, sur les autres plateformes, `AppleSignInUnavailable`. Apple ne donne l’adresse e-mail et le nom qu’à la première connexion de l’utilisateur à l’application : conservez-les donc à ce moment-là. `Nonce` entre dans la requête sous forme de son SHA-256 en hexadécimal minuscule, que contient la revendication `nonce` du jeton d’identité : le serveur hache le nonce qu’il a donné à l’application et compare. `cx.AppleCredentialState` indique si l’utilisateur l’a révoqué depuis. Dans les tests sans interface, `app.AppleSignIn` reçoit une `nsgotest.AppleSignInRequest` et fournit l’identifiant ou l’erreur.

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

L’application doit être signée avec l’entitlement Se connecter avec Apple, que `build` ajoute lorsque `nsgo.yaml` le demande ; sans lui, la feuille échoue :

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

Xcode enregistre la capacité pour les builds sur appareil depuis `nsgo dev` ; un profil de provisionnement dans `sign.profile` ou `sign.macos_profile` doit provenir d’un App ID où Se connecter avec Apple est activé. macOS ne l’accorde qu’avec un profil, de sorte qu’une image disque ou une exécution `nsgo dev` sur un Mac ne peut pas se connecter, pas plus que le simulateur, dont les builds ne revendiquent aucun entitlement de développeur.

## Achats intégrés

`cx.Products`, `cx.Purchase` et les appels qui les accompagnent vendent via l’App Store sur macOS, iOS et tvOS, là où `cx.Env().CanPurchase()` est vrai, dans une build dont le `nsgo.yaml` demande StoreKit :

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

Affichez les prix que donne la boutique, `DisplayPrice`, jamais des prix propres à l’application : la boutique fixe elle-même les prix de chaque vitrine. Un achat répond une seule fois, avec la transaction ou une erreur : `core.PurchaseCancelled` lorsque l’utilisateur ferme la feuille, `core.PurchasePending` tant qu’il attend une approbation, comme avec Demander l’autorisation d’acheter, et sinon `core.PurchaseFailed`, avec les mots de la boutique, ou `PurchasesUnavailable` ailleurs. Envoyez le `Signed` de la transaction, le JWS de la boutique, au serveur de l’application pour vérification, livrez ce qui a été acheté, puis terminez-la ; la boutique remet une transaction non terminée à l’application à chaque lancement.

`cx.ManageSubscriptions` ouvre l’interface de gestion des abonnements d’Apple (la feuille système sur iOS, la page des abonnements de l’App Store sur macOS et tvOS). `cx.RequestRefund` lance une demande de remboursement pour une transaction et répond `core.RefundSuccess` ou `core.RefundCancelled`.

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

`FinishTransaction` renvoie `PurchaseNotFound` pour une transaction déjà terminée, y compris celle que renvoie `CurrentEntitlements` ; un achat non consommable terminé reste possédé.

Enregistrez `OnPurchaseUpdate` au démarrage de l’application : les mises à jour qui arrivent avant tout gestionnaire attendent le premier. `cx.CurrentEntitlements` répond ce que l’utilisateur possède actuellement, pour le débloquer au lancement, et un bouton Restaurer les achats appelle `cx.SyncPurchases`, qui peut demander à l’utilisateur de se connecter. `AccountToken` est un UUID propre à l’application que portent la transaction et les notifications serveur de l’App Store. macOS ne vend que dans une build Mac App Store, et un App Clip ne vend rien ; Android, watchOS, Windows, Linux, le web et les mini-programmes répondent `PurchasesUnavailable` pour l’instant. Testez les achats avec `nsgotest`, dont `Products`, `PurchaseAnswer`, `UpdatePurchase` et `UnfinishedTransactions` remplacent la boutique. `app.PurchaseRequests` enregistre les opérations de la boutique sous forme de valeurs `nsgotest.PurchaseRequest`.

## Avis sur les boutiques

`cx.RequestReview()` demande une invite de notation intégrée à l’application à l’App Store sur macOS et iOS, ou à Google Play sur Android. `cx.Env().CanRequestReview()` indique si le service est disponible. La boutique décide si et quand afficher l’invite et ne signale aucun résultat. Utilisez une build de développement pour tester l’invite d’Apple. Les builds TestFlight la suppriment.

Les paquets Android autonomes incluent le SDK Play Review, son activité de dialogue et la requête de visibilité du Play Store ; leur construction ne nécessite ni SDK Android ni JDK. Un appareil sans Play Store activé signale le service comme indisponible. Testez un paquet publié à l’aide du [partage interne d’applications](https://developer.android.com/guide/playcore/in-app-review/test).

Lorsque vous intégrez NSGo, ajoutez `com.google.android.play:review:2.0.2` à l’hôte Gradle. Dans le manifeste de l’hôte, ajoutez `<package android:name="com.android.vending" />` sous `<queries>` afin que l’application puisse voir le Play Store. Si l’hôte réduit son code, préservez les API Play Review et Tasks avec les règles ci-dessous, car NSGo les charge par leur nom.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

Dans les tests, définissez `CanRequestReview` dans `nsgotest.Environment` et vérifiez `nsgotest.App.ReviewRequests`.
