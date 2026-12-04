---
title: Login e compras
description: Biometria, OAuth e Iniciar sessão com a Apple, compras no app e avaliações na loja.
group: Recursos de plataforma
order: 71
---

## Biometria

`cx.BiometricAvailability` informa se Face ID, Touch ID ou uma impressão digital do dispositivo está cadastrada; o Android não diz qual tipo está cadastrado, então ali ele relata impressão digital quando há uma cadastrada e, caso contrário, rosto quando o dispositivo tem hardware de reconhecimento facial. `cx.AuthenticateBiometric` pede ao sistema que confirme o usuário com um motivo, que não pode ser vazio, e relata sucesso, falha, cancelamento ou indisponibilidade. Ele não escolhe um fallback por código de acesso para o aplicativo.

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

Aplicativos com Face ID declaram `NSFaceIDUsageDescription` em `apple.info`; aplicativos Android listam `USE_BIOMETRIC` em `android.permissions`.

## Login

`cx.AuthSession` faz o login do usuário com um provedor OAuth na sessão de autenticação do sistema em vez de em uma web view: `ASWebAuthenticationSession` no macOS, iOS e watchOS, uma Custom Tab ou o navegador no Android, o navegador padrão no Windows, no Linux e em um Mac sem esquema, e um popup na web. Na web, a página de redirecionamento também envia seu callback por um `BroadcastChannel` de mesma origem, então um login se conclui quando a `Cross-Origin-Opener-Policy` do provedor separa o popup da página. Esse popup aparece como fechado para a página, então fechar um popup depois que ele mostrou a página do provedor só encerra a sessão como cancelada após 5 minutos; dê à sessão um botão de cancelar. O aplicativo cuida do protocolo: ele cria o verificador PKCE e o state, monta a URL de autorização para o redirecionamento que recebe e verifica o callback antes de trocar seu código. Cancelar não é falhar: `errors.Is(err, core.AuthCancelled)` identifica o usuário fechando a sessão, ou o `cancel` retornado encerrando-a.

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

O redirecionamento é `com.example.app:/oauth2redirect` onde um esquema está definido (Windows, Linux e Android precisam dele em `url_schemes` do `nsgo.yaml` para que o SO entregue o callback ao aplicativo em execução; a sessão do sistema do macOS, do iOS e do watchOS o captura sem essa declaração), e `http://127.0.0.1:<port>/oauth2redirect` no loopback dos desktops, então registre ambos com o provedor, muitas vezes como clientes separados. Deixe `Scheme` vazio para usar apenas o loopback, ou defina-o como `https` com `Host` para o domínio associado do aplicativo, que o iOS 17.4, o macOS 14.4 e o watchOS 10.4 capturam. O watchOS exige um esquema ou um domínio HTTPS associado; ele não tem fallback de loopback, e o mínimo existente do NSGo de watchOS 26 continua valendo. Uma aba de navegador fechada não informa nada a uma sessão de loopback, então dê a ela um `Timeout` ou um botão de cancelar. `Ephemeral` pede ao macOS, iOS e watchOS que não compartilhem os cookies do navegador, e solicita uma Custom Tab privada no Android onde o navegador a suporta; não presuma isolamento de cookies no Android. O tvOS e os mini programas respondem `core.AuthUnavailable` por enquanto.

O Android consome um callback correspondente antes do `OnOpenLinks` comum, e retornar sem um callback encerra a sessão como cancelada. Seu callback deve usar um esquema privado do aplicativo; um esquema vazio, um callback HTTPS ou um esquema não declarado retorna `core.AuthUnavailable`, assim como um runtime Android compilado antes das sessões de login.

Uma sessão de navegador consome apenas o link de callback correspondente; links não relacionados e atrasados ainda chegam a `OnOpenLinks`. Iniciar outra sessão de navegador para a mesma URI de callback cancela a anterior; URIs distintas podem aguardar em janelas diferentes.

Use exatamente o redirecionamento passado para a função da URL de autorização. Redirecionamentos de loopback na web e no desktop codificam caminhos Unicode e resolvem segmentos de ponto antes que a função os receba; um `Path` de loopback é texto decodificado, então um `%` literal também é escapado.

Os mini programas usam `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)` em vez disso. O callback recebe uma `core.MiniProgramCredential` com sua `Platform` (`MiniProgramWeChat`, `MiniProgramQQ`, `MiniProgramDouyin` ou `MiniProgramAlipay`) e um `Code` não vazio e de curta duração. Envie-o ao seu servidor para a troca de código do host; mantenha o segredo do aplicativo lá. Isso é `wx.login`/`qq.login`/`tt.login`, ou a autorização básica `auth_base` do Alipay, sem solicitar informações de perfil. Não abre uma URL nem executa um construtor de URL OAuth.

`cx.Env().CanSignInMiniProgram()` informa a disponibilidade da API do host. Outros alvos respondem `core.MiniProgramSignInUnavailable`; código sem `core.AccessMiniProgramSignIn` recebe `AccessDenied`. O Douyin pergunta silenciosamente por padrão: um host sem login retorna `MiniProgramSignInNotSignedIn`, e `MiniProgramSignInOptions{Prompt: true}` permite sua janela de login da conta do host. Fechar essa janela retorna `MiniProgramSignInCancelled`. Um código anônimo de dispositivo nunca conta como um usuário conectado. Os testes definem `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` e `app.MiniProgramSignIn`; `app.MiniProgramSignIns` registra as solicitações.

Um aplicativo cujas web views devem estar conectadas como o usuário já está em outro lugar, como em seu próprio navegador, escreve os cookies desse login com `cx.SetWebCookies`, incluindo os HttpOnly, que os scripts da página não podem definir, e então carrega as páginas: done roda quando o store os contém. O store é o persistente que todas as web views do aplicativo compartilham, então cookies com `Expires` sobrevivem ao aplicativo; views anônimas não os veem, exceto no Android, que mantém um store por aplicativo. HarmonyOS, a web, tvOS e watchOS respondem `Unavailable`.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

Para remover um cookie, escreva-o novamente com o mesmo nome, domínio e caminho e um `Expires` no passado; uma expiração zero cria um cookie de sessão. Aguarde o callback antes de carregar uma página que deva perceber a remoção.

No sentido inverso, `cx.WebCookies` lista os cookies do store, incluindo os HttpOnly e seu domínio, caminho, expiração e flags, que `document.cookie` não consegue ler, esteja ou não sendo exibida uma página do site: um `core.WebCookieFilter` escolhe os que uma requisição a uma `URL` enviaria, ou os de um `Domain` e de todos os hosts abaixo dele, e o filtro zero escolhe todos. Um aplicativo que chama o site a partir de Go com o login do usuário, ou que mostra onde o usuário está conectado, os lê dessa forma. `cx.ClearWebsiteData` desconecta o usuário de todos os sites: remove os cookies do store, o armazenamento local e de sessão, o IndexedDB, os service workers e os caches, e done roda quando eles desaparecem. O `CookieManager` do Android responde apenas os nomes e valores que uma URL enviaria, então ali apenas um filtro `URL` lista, preenchendo `Domain` com seu host e deixando os outros campos vazios, e um filtro `Domain` ou o filtro zero responde `Unavailable`; limpar ali mantém o cache HTTP. HarmonyOS, a web, tvOS e watchOS respondem `Unavailable` a ambos.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Iniciar sessão com a Apple

`cx.SignInWithApple` exibe a folha do sistema de Iniciar sessão com a Apple a partir do próprio botão do aplicativo no macOS, iOS e tvOS, onde `cx.Env().CanSignInWithApple()` é verdadeiro. Ele responde uma vez com a credencial ou com um erro: `core.AppleSignInCancelled` quando o usuário fecha a folha, o que não é uma falha, caso contrário `AppleSignInFailed` ou, em outras plataformas, `AppleSignInUnavailable`. A Apple fornece o e-mail e o nome apenas no primeiro login do usuário no aplicativo, então guarde-os nesse momento. `Nonce` vai na solicitação como seu SHA-256 em hexadecimal minúsculo, que a claim `nonce` do token de identidade contém: o servidor calcula o hash do nonce que deu ao aplicativo e compara. `cx.AppleCredentialState` informa se o usuário a revogou desde então. Em testes headless, `app.AppleSignIn` recebe uma `nsgotest.AppleSignInRequest` e fornece a credencial ou o erro.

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

O aplicativo deve ser assinado com o entitlement de Iniciar sessão com a Apple, que `build` adiciona quando o `nsgo.yaml` o solicita; sem ele, a folha falha:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

O Xcode registra a capacidade para builds de dispositivo a partir de `nsgo dev`; um perfil de provisionamento em `sign.profile` ou `sign.macos_profile` deve vir de um App ID com Iniciar sessão com a Apple ativado. O macOS só a concede com um perfil, então uma imagem de disco ou uma execução de `nsgo dev` em um Mac não consegue fazer login, nem o simulador, cujas builds não reivindicam nenhum entitlement de desenvolvedor.

## Compras no aplicativo

`cx.Products`, `cx.Purchase` e as chamadas ao lado deles vendem pela App Store no macOS, iOS e tvOS, onde `cx.Env().CanPurchase()` é verdadeiro, em uma build cujo `nsgo.yaml` solicita o StoreKit:

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

Mostre os preços que a loja fornece, `DisplayPrice`, nunca preços do próprio aplicativo: a loja define o preço de cada storefront por conta própria. Uma compra responde uma vez, com a transação ou um erro: `core.PurchaseCancelled` quando o usuário fecha a folha, `core.PurchasePending` enquanto aguarda aprovação, como faz o Pedir para Comprar, e caso contrário `core.PurchaseFailed`, com as palavras da loja, ou `PurchasesUnavailable` em outros lugares. Envie o `Signed` da transação, o JWS da loja, ao servidor do aplicativo para verificação, entregue o que foi comprado e então finalize-a; a loja entrega novamente uma transação não finalizada ao aplicativo a cada inicialização.

`cx.ManageSubscriptions` abre a interface de gerenciamento de assinaturas da Apple (a folha do sistema no iOS, a página de assinaturas da App Store no macOS e no tvOS). `cx.RequestRefund` inicia uma solicitação de reembolso para uma transação e responde `core.RefundSuccess` ou `core.RefundCancelled`.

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

`FinishTransaction` retorna `PurchaseNotFound` para uma transação já finalizada, incluindo uma retornada por `CurrentEntitlements`; um item não consumível finalizado continua sendo do usuário.

Registre `OnPurchaseUpdate` quando o aplicativo iniciar: atualizações que chegam antes de qualquer handler aguardam o primeiro. `cx.CurrentEntitlements` responde o que o usuário possui agora, para desbloqueá-lo na inicialização, e um botão Restaurar compras chama `cx.SyncPurchases`, que pode pedir ao usuário que faça login. `AccountToken` é um UUID do próprio aplicativo que a transação e as notificações de servidor da App Store carregam. O macOS só vende em uma build da Mac App Store, e um App Clip não vende nada; Android, watchOS, Windows, Linux, a web e os mini programas respondem `PurchasesUnavailable` por enquanto. Teste as compras com `nsgotest`, cujos `Products`, `PurchaseAnswer`, `UpdatePurchase` e `UnfinishedTransactions` substituem a loja. `app.PurchaseRequests` registra as operações da loja como valores `nsgotest.PurchaseRequest`.

## Avaliações na loja

`cx.RequestReview()` solicita uma janela de avaliação dentro do aplicativo à App Store no macOS e iOS, ou ao Google Play no Android. `cx.Env().CanRequestReview()` informa se o serviço está disponível. A loja decide se e quando mostrar a janela e não relata nenhum resultado. Use uma build de desenvolvimento para testar a janela da Apple. Builds do TestFlight a suprimem.

Pacotes Android independentes incluem o SDK do Play Review, sua activity de diálogo e a consulta de visibilidade da Play Store; compilá-los não exige o Android SDK nem o JDK. Um dispositivo sem a Play Store ativada relata o serviço como indisponível. Teste um pacote lançado usando o [Compartilhamento interno de apps](https://developer.android.com/guide/playcore/in-app-review/test).

Ao incorporar o NSGo, adicione `com.google.android.play:review:2.0.2` ao host Gradle. No manifesto do host, adicione `<package android:name="com.android.vending" />` em `<queries>` para que o aplicativo possa ver a Play Store. Se o host reduzir seu código, preserve as APIs do Play Review e de Tasks com as regras abaixo, já que o NSGo as carrega pelo nome.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

Em testes, defina `CanRequestReview` em `nsgotest.Environment` e verifique `nsgotest.App.ReviewRequests`.
