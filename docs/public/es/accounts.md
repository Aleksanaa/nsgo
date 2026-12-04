---
title: Inicio de sesión y compras
description: Biometría, OAuth e Iniciar sesión con Apple, compras dentro de la app y reseñas en la tienda.
group: Funciones de plataforma
order: 71
---

## Biometría

`cx.BiometricAvailability` informa de si hay registrados Face ID, Touch ID o una huella dactilar del dispositivo; Android no indica qué tipo está registrado, así que allí informa de una huella dactilar cuando hay una registrada y, en caso contrario, de rostro cuando el dispositivo tiene hardware facial. `cx.AuthenticateBiometric` pide al sistema que confirme al usuario con un motivo, que no debe estar vacío, e informa de éxito, fallo, cancelación o falta de disponibilidad. No elige un código de acceso alternativo para la aplicación.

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

Las aplicaciones con Face ID declaran `NSFaceIDUsageDescription` en `apple.info`; las aplicaciones Android incluyen `USE_BIOMETRIC` en `android.permissions`.

## Inicio de sesión

`cx.AuthSession` inicia la sesión del usuario con un proveedor OAuth en la sesión de autenticación del sistema en lugar de en una vista web: `ASWebAuthenticationSession` en macOS, iOS y watchOS, una Custom Tab o el navegador en Android, el navegador predeterminado en Windows, Linux y un Mac sin esquema, y una ventana emergente en la web. En la web, la página de redirección también envía su retorno por un `BroadcastChannel` del mismo origen, de modo que el inicio de sesión se completa cuando la `Cross-Origin-Opener-Policy` del proveedor separa la ventana emergente de la página. Esa ventana emergente aparece como cerrada para la página, así que cerrar una ventana emergente después de que mostrara la página del proveedor termina la sesión como cancelada solo al cabo de 5 minutos; da a la sesión un botón de cancelar. La aplicación se encarga del protocolo: genera el verificador PKCE y el estado, construye la URL de autorización para la redirección que se le da y comprueba el retorno antes de canjear su código. Cancelar no es fallar: `errors.Is(err, core.AuthCancelled)` indica que el usuario cerró la sesión, o que la función `cancel` devuelta la terminó.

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

La redirección es `com.example.app:/oauth2redirect` cuando hay un esquema establecido (Windows, Linux y Android lo necesitan en los `url_schemes` de `nsgo.yaml` para que el sistema operativo entregue el retorno a la aplicación en ejecución; la sesión del sistema de macOS, iOS y watchOS lo captura sin esa declaración), y `http://127.0.0.1:<port>/oauth2redirect` en el loopback de los escritorios, así que registra ambas con el proveedor, a menudo como clientes independientes. Deja `Scheme` vacío para usar solo loopback, o establécelo en `https` con `Host` para el dominio asociado de la aplicación, que capturan iOS 17.4, macOS 14.4 y watchOS 10.4. watchOS requiere un esquema o un dominio HTTPS asociado; no tiene alternativa de loopback, y sigue aplicándose el mínimo de watchOS 26 existente en NSGo. Una pestaña del navegador cerrada no indica nada a una sesión de loopback, así que dale un `Timeout` o un botón de cancelar. `Ephemeral` pide a macOS, iOS y watchOS que no compartan las cookies del navegador, y solicita una Custom Tab privada en Android cuando el navegador la admite; no des por hecho el aislamiento de cookies en Android. tvOS y los miniprogramas responden `core.AuthUnavailable` por ahora.

Android consume un retorno coincidente antes que los `OnOpenLinks` ordinarios, y volver sin un retorno termina la sesión como cancelada. Su retorno debe usar un esquema privado propiedad de la aplicación; un esquema vacío, un retorno HTTPS o un esquema no declarado devuelve `core.AuthUnavailable`, igual que un entorno de ejecución de Android compilado antes de las sesiones de inicio de sesión.

Una sesión de navegador consume solo su enlace de retorno coincidente; los enlaces no relacionados y tardíos siguen llegando a `OnOpenLinks`. Iniciar otra sesión de navegador para el mismo URI de retorno cancela la anterior; URI distintos pueden esperar en ventanas diferentes.

Usa la redirección exacta que se pasa a la función de URL de autorización. Las redirecciones de la web y de loopback del escritorio codifican las rutas Unicode y resuelven los segmentos de punto antes de que la función las reciba; un `Path` de loopback es texto decodificado, así que también se escapa un `%` literal.

Los miniprogramas usan en su lugar `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)`. La función de retorno recibe una `core.MiniProgramCredential` con su `Platform` (`MiniProgramWeChat`, `MiniProgramQQ`, `MiniProgramDouyin` o `MiniProgramAlipay`) y un `Code` no vacío de corta duración. Envíalo a tu servidor para el intercambio de código del anfitrión; guarda allí el secreto de la aplicación. Esto es `wx.login`/`qq.login`/`tt.login`, o la autorización básica `auth_base` de Alipay, sin solicitar información del perfil. No abre una URL ni ejecuta un constructor de URL de OAuth.

`cx.Env().CanSignInMiniProgram()` informa de la disponibilidad de la API del anfitrión. Los demás destinos responden `core.MiniProgramSignInUnavailable`; el código sin `core.AccessMiniProgramSignIn` obtiene `AccessDenied`. Douyin pregunta de forma silenciosa de forma predeterminada: un anfitrión sin sesión iniciada devuelve `MiniProgramSignInNotSignedIn`, y `MiniProgramSignInOptions{Prompt: true}` permite su ventana de inicio de sesión de la cuenta del anfitrión. Cerrar esa ventana devuelve `MiniProgramSignInCancelled`. Un código anónimo de dispositivo nunca cuenta como un usuario con sesión iniciada. Las pruebas establecen `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` y `app.MiniProgramSignIn`; `app.MiniProgramSignIns` registra las solicitudes.

Una aplicación cuyas vistas web deban tener iniciada la sesión del usuario tal como ya la tiene en otro lugar, como en su propio navegador, escribe las cookies de ese inicio de sesión con `cx.SetWebCookies`, incluidas las HttpOnly, que los scripts de la página no pueden establecer, y luego carga las páginas: done se ejecuta una vez que el almacén las contiene. El almacén es el persistente que comparten todas las vistas web de la aplicación, así que las cookies con `Expires` sobreviven a la aplicación; las vistas de incógnito no las ven, salvo en Android, que mantiene un almacén por aplicación. HarmonyOS, la web, tvOS y watchOS responden `Unavailable`.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

Para eliminar una cookie, escríbela de nuevo con el mismo nombre, dominio y ruta y un `Expires` en el pasado; una caducidad cero crea una cookie de sesión. Espera a la función de retorno antes de cargar una página que deba observar la eliminación.

A la inversa, `cx.WebCookies` enumera las cookies del almacén, incluidas las HttpOnly y su dominio, ruta, caducidad y marcas, que `document.cookie` no puede leer, se esté mostrando o no una página del sitio: un `core.WebCookieFilter` elige las que enviaría una petición a una `URL`, o las de un `Domain` y de todos los hosts que dependen de él, y el filtro cero todas. Una aplicación que llama al sitio desde Go con el inicio de sesión del usuario, o que muestra dónde tiene iniciada la sesión el usuario, las lee de esta forma. `cx.ClearWebsiteData` cierra la sesión del usuario en todos los sitios: elimina las cookies del almacén, el almacenamiento local y de sesión, IndexedDB, los service workers y las cachés, y done se ejecuta una vez que han desaparecido. El `CookieManager` de Android solo responde con los nombres y valores que enviaría una URL, así que allí solo enumera un filtro `URL`, que rellena `Domain` con su host y deja vacíos los demás campos, y un filtro `Domain` o el filtro cero responden `Unavailable`; borrar allí deja la caché HTTP. HarmonyOS, la web, tvOS y watchOS responden `Unavailable` a ambos.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Iniciar sesión con Apple

`cx.SignInWithApple` muestra la hoja Iniciar sesión con Apple del sistema desde el propio botón de la aplicación en macOS, iOS y tvOS, donde `cx.Env().CanSignInWithApple()` es true. Responde una vez con la credencial, o con un error: `core.AppleSignInCancelled` cuando el usuario cierra la hoja, que no es un fallo, y en otro caso `AppleSignInFailed` o, en otras plataformas, `AppleSignInUnavailable`. Apple da el correo electrónico y el nombre solo en el primer inicio de sesión del usuario en la aplicación, así que guárdalos en ese momento. `Nonce` entra en la solicitud como su SHA-256 en hexadecimal en minúsculas, que contiene la declaración `nonce` del token de identidad: el servidor calcula el hash del nonce que dio a la aplicación y lo compara. `cx.AppleCredentialState` indica si el usuario la ha revocado desde entonces. En las pruebas sin interfaz gráfica, `app.AppleSignIn` recibe una `nsgotest.AppleSignInRequest` y proporciona la credencial o el error.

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

La aplicación debe estar firmada con el entitlement de Iniciar sesión con Apple, que `build` añade cuando `nsgo.yaml` lo solicita; sin él la hoja falla:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

Xcode registra la capacidad para las compilaciones de dispositivo de `nsgo dev`; un perfil de aprovisionamiento en `sign.profile` o `sign.macos_profile` debe proceder de un App ID con Iniciar sesión con Apple activado. macOS solo la concede con un perfil, así que una imagen de disco o una ejecución de `nsgo dev` en un Mac no pueden iniciar sesión, ni tampoco el simulador, cuyas compilaciones no reclaman ningún entitlement de desarrollador.

## Compras dentro de la aplicación

`cx.Products`, `cx.Purchase` y las llamadas que las acompañan venden a través de la App Store en macOS, iOS y tvOS, donde `cx.Env().CanPurchase()` es true, en una compilación cuyo `nsgo.yaml` solicita StoreKit:

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

Muestra los precios que da la tienda, `DisplayPrice`, nunca precios propios de la aplicación: la tienda fija los precios de cada escaparate por sí misma. Una compra responde una vez, con la transacción o con un error: `core.PurchaseCancelled` cuando el usuario cierra la hoja, `core.PurchasePending` mientras espera aprobación, como ocurre con Preguntar para comprar, y en otro caso `core.PurchaseFailed`, con las palabras de la tienda, o `PurchasesUnavailable` en otras plataformas. Envía el `Signed` de la transacción, el JWS de la tienda, al servidor de la aplicación para verificarlo, entrega lo que se compró y luego finalízala; la tienda vuelve a entregar a la aplicación una transacción sin finalizar en cada inicio.

`cx.ManageSubscriptions` abre la interfaz de gestión de suscripciones de Apple (la hoja del sistema en iOS, la página de suscripciones de la App Store en macOS y tvOS). `cx.RequestRefund` inicia una solicitud de reembolso para una transacción y responde `core.RefundSuccess` o `core.RefundCancelled`.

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

`FinishTransaction` devuelve `PurchaseNotFound` para una transacción ya finalizada, incluida una devuelta por `CurrentEntitlements`; un artículo no consumible finalizado sigue siendo propiedad del usuario.

Registra `OnPurchaseUpdate` al iniciarse la aplicación: las actualizaciones que llegan antes de cualquier manejador esperan al primero. `cx.CurrentEntitlements` responde con lo que posee ahora el usuario, para desbloquearlo al iniciar, y un botón Restaurar compras llama a `cx.SyncPurchases`, que puede pedir al usuario que inicie sesión. `AccountToken` es un UUID propio de la aplicación que llevan la transacción y las notificaciones del servidor de la App Store. macOS solo vende en una compilación para la Mac App Store, y un App Clip no vende nada; Android, watchOS, Windows, Linux, la web y los miniprogramas responden `PurchasesUnavailable` por ahora. Prueba las compras con `nsgotest`, cuyos `Products`, `PurchaseAnswer`, `UpdatePurchase` y `UnfinishedTransactions` sustituyen a la tienda. `app.PurchaseRequests` registra las operaciones de la tienda como valores `nsgotest.PurchaseRequest`.

## Reseñas en la tienda

`cx.RequestReview()` solicita un aviso de valoración dentro de la aplicación a la App Store en macOS e iOS, o a Google Play en Android. `cx.Env().CanRequestReview()` informa de si el servicio está disponible. La tienda decide si muestra el aviso y cuándo, y no informa de ningún resultado. Usa una compilación de desarrollo para probar el aviso de Apple. Las compilaciones de TestFlight lo suprimen.

Los paquetes independientes de Android incluyen el SDK de Play Review, su actividad de diálogo y la consulta de visibilidad de Play Store; compilarlos no necesita el SDK de Android ni el JDK. Un dispositivo sin una Play Store habilitada informa de que el servicio no está disponible. Prueba un paquete publicado mediante [Internal App Sharing](https://developer.android.com/guide/playcore/in-app-review/test).

Al integrar NSGo, añade `com.google.android.play:review:2.0.2` al anfitrión Gradle. En el manifiesto del anfitrión, añade `<package android:name="com.android.vending" />` dentro de `<queries>` para que la aplicación pueda ver la Play Store. Si el anfitrión reduce su código, conserva las API de Play Review y Tasks con las reglas siguientes, ya que NSGo las carga por nombre.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

En las pruebas, establece `CanRequestReview` en `nsgotest.Environment` y comprueba `nsgotest.App.ReviewRequests`.
