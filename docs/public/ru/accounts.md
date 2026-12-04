---
title: Вход и покупки
description: Биометрия, OAuth и «Вход с Apple», встроенные покупки и отзывы в магазине.
group: Возможности платформ
order: 71
---

## Биометрия

`cx.BiometricAvailability` сообщает, зарегистрированы ли Face ID, Touch ID или отпечаток пальца на устройстве; Android не сообщает, какой вид зарегистрирован, поэтому там сообщается отпечаток пальца, если он зарегистрирован, а иначе — лицо, если у устройства есть оборудование для распознавания лица. `cx.AuthenticateBiometric` просит систему подтвердить пользователя с указанием причины, которая не должна быть пустой, и сообщает об успехе, неудаче, отмене или недоступности. Он не выбирает за приложение запасной вариант с кодом-паролем.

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

Приложения с Face ID объявляют `NSFaceIDUsageDescription` в `apple.info`; приложения Android перечисляют `USE_BIOMETRIC` в `android.permissions`.

## Вход в систему

`cx.AuthSession` выполняет вход пользователя через поставщика OAuth в системном сеансе аутентификации, а не в веб-представлении: `ASWebAuthenticationSession` на macOS, iOS и watchOS, Custom Tab или браузер на Android, браузер по умолчанию на Windows, Linux и на Mac без схемы, а также всплывающее окно в вебе. В вебе страница перенаправления также отправляет свой обратный вызов через `BroadcastChannel` того же источника, поэтому вход завершается, даже когда `Cross-Origin-Opener-Policy` поставщика отрезает всплывающее окно от страницы. Такое всплывающее окно выглядит для страницы закрытым, поэтому закрытие всплывающего окна после того, как оно показало страницу поставщика, завершает сеанс как отменённый лишь через 5 минут; дайте сеансу кнопку отмены. Протоколом занимается приложение: оно создаёт верификатор PKCE и state, строит URL авторизации для переданного ему перенаправления и проверяет обратный вызов, прежде чем обменять его код. Отмена не является неудачей: `errors.Is(err, core.AuthCancelled)` распознаёт закрытие сеанса пользователем или его завершение возвращённой функцией `cancel`.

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

Перенаправление имеет вид `com.example.app:/oauth2redirect`, если задана схема (Windows, Linux и Android нужна эта схема в `url_schemes` в `nsgo.yaml`, чтобы ОС передала обратный вызов запущенному приложению; системный сеанс macOS, iOS и watchOS перехватывает его без такого объявления), и `http://127.0.0.1:<port>/oauth2redirect` для loopback на настольных системах, поэтому зарегистрируйте оба у поставщика, часто как отдельных клиентов. Оставьте `Scheme` пустым только для loopback или задайте `https` вместе с `Host` для связанного домена приложения, который перехватывают iOS 17.4, macOS 14.4 и watchOS 10.4. watchOS требует схему или связанный домен HTTPS; запасного варианта с loopback там нет, и действующий минимум NSGo watchOS 26 по-прежнему применяется. Закрытая вкладка браузера ничего не сообщает сеансу loopback, поэтому задайте ему `Timeout` или кнопку отмены. `Ephemeral` просит macOS, iOS и watchOS не разделять cookie браузера и запрашивает приватный Custom Tab на Android, если браузер его поддерживает; не рассчитывайте на изоляцию cookie на Android. tvOS и мини-программы пока отвечают `core.AuthUnavailable`.

Android обрабатывает подходящий обратный вызов раньше обычного `OnOpenLinks`, а возврат без обратного вызова завершает сеанс как отменённый. Его обратный вызов должен использовать частную схему, принадлежащую приложению; пустая схема, обратный вызов HTTPS или необъявленная схема возвращают `core.AuthUnavailable`, как и среда выполнения Android, собранная до появления сеансов входа.

Сеанс браузера обрабатывает только подходящую ему ссылку обратного вызова; посторонние и запоздавшие ссылки по-прежнему доходят до `OnOpenLinks`. Запуск ещё одного сеанса браузера для того же URI обратного вызова отменяет предыдущий; разные URI могут ожидать в разных окнах.

Используйте в точности то перенаправление, которое передано функции URL авторизации. Перенаправления loopback в вебе и на настольных системах кодируют пути с Unicode и разрешают сегменты с точками до того, как их получит функция; `Path` для loopback — это декодированный текст, поэтому буквальный `%` тоже экранируется.

Мини-программы вместо этого используют `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)`. Функция обратного вызова получает `core.MiniProgramCredential` с его `Platform` (`MiniProgramWeChat`, `MiniProgramQQ`, `MiniProgramDouyin` или `MiniProgramAlipay`) и непустым краткоживущим `Code`. Отправьте его на свой сервер для обмена кода у хоста; храните секрет приложения там. Это `wx.login`/`qq.login`/`tt.login` или базовая авторизация `auth_base` в Alipay без запроса сведений профиля. Он не открывает URL и не запускает построитель URL OAuth.

`cx.Env().CanSignInMiniProgram()` сообщает о доступности API хоста. Другие цели отвечают `core.MiniProgramSignInUnavailable`; код без `core.AccessMiniProgramSignIn` получает `AccessDenied`. Douyin по умолчанию запрашивает без интерфейса: хост без выполненного входа возвращает `MiniProgramSignInNotSignedIn`, а `MiniProgramSignInOptions{Prompt: true}` разрешает его окно входа в учётную запись хоста. Закрытие этого окна возвращает `MiniProgramSignInCancelled`. Анонимный код устройства никогда не считается пользователем, выполнившим вход. Тесты задают `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` и `app.MiniProgramSignIn`; `app.MiniProgramSignIns` записывает запросы.

Приложение, чьи веб-представления должны быть авторизованы так же, как пользователь уже авторизован в другом месте, например в собственном браузере, записывает cookie этого входа с помощью `cx.SetWebCookies`, включая HttpOnly, которые сценарии страницы установить не могут, а затем загружает страницы: done выполняется, когда хранилище их содержит. Это постоянное хранилище, общее для всех веб-представлений приложения, поэтому cookie с `Expires` переживают приложение; представления в режиме инкогнито их не видят, кроме как на Android, где одно хранилище на приложение. HarmonyOS, веб, tvOS и watchOS отвечают `Unavailable`.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

Чтобы удалить один cookie, запишите его снова с тем же именем, доменом и путём и с `Expires` в прошлом; нулевой срок действия создаёт сеансовый cookie. Дождитесь обратного вызова, прежде чем загружать страницу, которая должна увидеть удаление.

В обратную сторону, `cx.WebCookies` перечисляет cookie хранилища, включая HttpOnly и их домен, путь, срок действия и флаги, которые не может прочитать `document.cookie`, независимо от того, показывается ли страница сайта: `core.WebCookieFilter` выбирает те, которые отправил бы запрос к `URL`, или те, что относятся к `Domain` и всем хостам под ним, а нулевой фильтр — все. Приложение, которое обращается к сайту из Go с данными входа пользователя или показывает, где пользователь авторизован, читает их именно так. `cx.ClearWebsiteData` выполняет выход пользователя со всех сайтов: удаляет cookie хранилища, локальное и сеансовое хранилище, IndexedDB, service workers и кэши, а done выполняется, когда всё это удалено. `CookieManager` в Android отвечает только именами и значениями, которые отправил бы URL, поэтому там выдаёт список только фильтр `URL`, заполняя `Domain` его хостом и оставляя остальные поля пустыми, а фильтр `Domain` или нулевой фильтр отвечают `Unavailable`; очистка там оставляет HTTP-кэш. HarmonyOS, веб, tvOS и watchOS отвечают `Unavailable` на оба вызова.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Вход с Apple

`cx.SignInWithApple` показывает системный лист «Вход с Apple» по нажатию собственной кнопки приложения на macOS, iOS и tvOS, где `cx.Env().CanSignInWithApple()` равно true. Он отвечает один раз учётными данными или ошибкой: `core.AppleSignInCancelled`, если пользователь закрыл лист, что не является неудачей, иначе `AppleSignInFailed` или, на других платформах, `AppleSignInUnavailable`. Apple выдаёт адрес электронной почты и имя только при первом входе пользователя в приложение, поэтому сохраните их в этот момент. `Nonce` попадает в запрос в виде своего SHA-256 в шестнадцатеричной записи в нижнем регистре, который содержит утверждение `nonce` токена удостоверения: сервер хеширует nonce, который он выдал приложению, и сравнивает. `cx.AppleCredentialState` сообщает, не отозвал ли пользователь их с тех пор. В тестах без интерфейса `app.AppleSignIn` получает `nsgotest.AppleSignInRequest` и предоставляет учётные данные или ошибку.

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

Приложение должно быть подписано с entitlement Sign in with Apple, которое `build` добавляет, когда его запрашивает `nsgo.yaml`; без него лист завершается ошибкой:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

Xcode регистрирует эту возможность для сборок на устройства из `nsgo dev`; профиль обеспечения в `sign.profile` или `sign.macos_profile` должен происходить от App ID с включённым Sign in with Apple. macOS предоставляет её только с профилем, поэтому образ диска или запуск `nsgo dev` на Mac не могут выполнить вход, как и симулятор, сборки для которого не заявляют entitlements разработчика.

## Встроенные покупки

`cx.Products`, `cx.Purchase` и сопутствующие вызовы продают через App Store на macOS, iOS и tvOS, где `cx.Env().CanPurchase()` равно true, в сборке, чей `nsgo.yaml` запрашивает StoreKit:

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

Показывайте цены, которые выдаёт магазин, `DisplayPrice`, и никогда — собственные цены приложения: магазин сам назначает цену для каждой витрины. Покупка отвечает один раз транзакцией или ошибкой: `core.PurchaseCancelled`, если пользователь закрыл лист, `core.PurchasePending`, пока она ожидает одобрения, как при «Попросить купить», а иначе `core.PurchaseFailed` со словами магазина или `PurchasesUnavailable` на других платформах. Отправьте `Signed` транзакции, то есть JWS магазина, на сервер приложения для проверки, выдайте купленное, а затем завершите её; магазин снова передаёт незавершённую транзакцию приложению при каждом запуске.

`cx.ManageSubscriptions` открывает интерфейс управления подписками Apple (системный лист на iOS, страницу подписок App Store на macOS и tvOS). `cx.RequestRefund` начинает запрос возврата средств для транзакции и отвечает `core.RefundSuccess` или `core.RefundCancelled`.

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

`FinishTransaction` возвращает `PurchaseNotFound` для уже завершённой транзакции, включая ту, что вернул `CurrentEntitlements`; завершённая нерасходуемая покупка остаётся во владении.

Регистрируйте `OnPurchaseUpdate` при запуске приложения: обновления, пришедшие раньше любого обработчика, ждут первого. `cx.CurrentEntitlements` отвечает, чем пользователь владеет сейчас, чтобы разблокировать это при запуске, а кнопка «Восстановить покупки» вызывает `cx.SyncPurchases`, который может попросить пользователя войти в систему. `AccountToken` — собственный UUID приложения, который содержат транзакция и серверные уведомления App Store. macOS продаёт только в сборке для Mac App Store, а App Clip не продаёт ничего; Android, watchOS, Windows, Linux, веб и мини-программы пока отвечают `PurchasesUnavailable`. Тестируйте покупки с помощью `nsgotest`, чьи `Products`, `PurchaseAnswer`, `UpdatePurchase` и `UnfinishedTransactions` заменяют магазин. `app.PurchaseRequests` записывает операции магазина как значения `nsgotest.PurchaseRequest`.

## Отзывы в магазине

`cx.RequestReview()` запрашивает внутри приложения окно оценки из App Store на macOS и iOS или из Google Play на Android. `cx.Env().CanRequestReview()` сообщает, доступна ли служба. Магазин решает, показывать ли окно и когда, и не сообщает результата. Для проверки окна Apple используйте сборку для разработки. Сборки TestFlight его подавляют.

Автономные пакеты Android включают Play Review SDK, его активность диалога и запрос видимости Play Store; для их сборки не нужны ни Android SDK, ни JDK. Устройство без включённого Play Store сообщает, что служба недоступна. Проверьте выпущенный пакет с помощью [Internal App Sharing](https://developer.android.com/guide/playcore/in-app-review/test).

При встраивании NSGo добавьте `com.google.android.play:review:2.0.2` в хост Gradle. В манифесте хоста добавьте `<package android:name="com.android.vending" />` в `<queries>`, чтобы приложение видело Play Store. Если хост сжимает свой код, сохраните API Play Review и Tasks с помощью правил ниже, поскольку NSGo загружает их по имени.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

В тестах задайте `CanRequestReview` в `nsgotest.Environment` и проверяйте `nsgotest.App.ReviewRequests`.
