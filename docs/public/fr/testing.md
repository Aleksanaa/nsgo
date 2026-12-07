---
title: Tests
description: Tester une application comme un utilisateur s'en sert, sans fenêtre ou dans une fenêtre native.
group: Chaîne d’outils
order: 56
---

## Un test

`nsgotest` démarre l'application sans fenêtre. Un test trouve les contrôles par leur texte, leur rôle ou leur identifiant de test et s'en sert comme une personne :

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

`TestMain` doit appeler `nsgotest.Main`, ce qui permet aux mêmes tests de tourner sur de vraies plateformes. Pour préparer et nettoyer autour des tests, utilisez `MainFunc` :

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

Une application démarrée avec une fonction, `nsgo.Run(func(app *core.Scope) {...})`, se teste avec `nsgotest.StartApp`. Un agent peut aussi [enregistrer un test](debugging.md#enregistrer-un-test) pour vous.

## Trouver des vues

| Sélecteur | Trouve |
| --- | --- |
| `text:Save` | Une vue affichant ce texte |
| `id:save` | Le `TestID` d'une vue |
| `role:header Inbox` | Un rôle, avec un nom |
| `label:Delete` | Une étiquette accessible |
| `id:list >> text:Milk` | Une correspondance dans une autre |

`app.Find` renvoie l'unique correspondance, `app.Exists` vérifie, et `app.Texts` liste le texte.

## Étapes

- **Appuyer et taper** : `Press`, `DoublePress`, `LongPress`, `Type`, `Clear`, `Key("mod+a")`.
- **Pointeur** : `Hover`, `RightClick`, `Drag`, `DragTo`, `Pan`, `Pinch`, `Scroll`, `ScrollIntoView`.
- **Focus** : `Focus`, puis `Key("Return")`.
- **Menus et alertes** : `ChooseMenu`, `ChoosePopup` ; `Alerts()` liste les alertes et `Answer` choisit une action. Une alerte sans réponse reçoit son action d'annulation.
- **Fenêtres** : `Surfaces()` liste fenêtres, panneaux et icônes de barre d'état ; `Surface("title:Settings")` agit sur l'une. `CloseWindow` et `RequestQuit` testent la fermeture.
- **Système** : `OpenLinks`, `ReceiveShare`, `DropFiles`, `DragFilesOut`, et les demandes faites par l'application, comme `app.Shares`.
- **Manettes** : `ConnectGamepad`, `SetGamepadButton` et `SetGamepadAxis`.
- **Côté application** : `app.Post(fn)` exécute du code sur la goroutine de l'application.

Chaque étape attend que l'application se stabilise et que ses animations finissent.

### Simulacres

- `nsgotest.NewHTTPTransport` répond aux requêtes HTTP dans le processus, sans fenêtre et sur le web.
- `nsgotest.Storage` démarre avec des données enregistrées ; `nsgotest.Environment` fixe la plateforme, l'apparence, l'idiome et plus ; `nsgotest.Locale` et `nsgotest.Idiom` fixent une seule chose.
- Les exécutions sans fenêtre utilisent l'idiome téléphone ; passez `nsgotest.Idiom(core.IdiomDesktop)` pour les mises en page de bureau.

## Temps

L'application tourne sur une horloge de test qui commence le 2026-01-01 et n'avance que quand le test la fait avancer. `app.Advance(d)` exécute les minuteurs à leur échéance. `app.FastForward(d)` saute en avant.

- Mesurez le temps dans l'application avec `cx.Now()` et `cx.WallTime()`, pas `time.Now()`, pour que les tests puissent le déplacer.
- Attendez le travail d'autres goroutines avec `app.WaitFor`, `WaitForGone` ou `WaitUntil` ; leurs délais sont en temps réel.
- `nsgotest.WallTime(t0)` fixe la date du jour, pour les écrans qui en dépendent.
- `nsgotest.ManualFrames()` arrête les animations pour les inspecter à mi-course avec `Advance`.

## Lancer les tests

```sh
nsgo test
```

- `-run` choisit des tests ; `-failfast` s'arrête au premier échec.
- `-junit report.xml` écrit un rapport ; `-trace` affiche les mises à jour de chaque étape.
- `-bench` lance les benchmarks ; `-json` transmet la sortie de `go test`.
- `nsgo test . ./cmd/...` accepte des motifs de packages ; sans motif, il teste tout en dessous.
- Les options après `--` vont à `go test` : `nsgo test ./pkg -- -count=3`.
- `-timeout 20m` avant le chemin fixe le délai maximal de Go pour chaque paquet ; `-timeout 0` le désactive. Sans cette option, Go utilise son délai par défaut. Un `-- -timeout=30m` placé après le chemin est prioritaire.
- Faites du fuzzing avec `nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`.

Ne touchez aux signaux et scopes que depuis la goroutine de l'application ; utilisez `cx.Post` depuis les workers. Les tests détectent les violations.

## Lancer sur une plateforme

Les mêmes tests tournent dans une vraie fenêtre, avec la saisie propre à la plateforme :

```sh
nsgo test -target macos
```

Cibles : `macos`, `windows`, `linux`, `web`, `ios`, `ios_simulator`, `tvos_simulator`, `watchos_simulator`, `android`, ou `all`.

- `app.Screenshot("en/library")` enregistre un PNG sous `.nsgo/test/screenshots/<target>/`. `app.Capture()` renvoie l'image.
- Les fenêtres de test ne volent pas le focus de l'application dans laquelle vous travaillez. `-activate` le leur permet, quand un test en a besoin.
- Sur téléphone, les tests s'installent à côté de votre application et sont retirés ensuite.
- `-timeout` fixe l'échéance de chaque test, trois minutes par défaut.
- `-env KEY=VALUE` transmet une variable aux tests, même sur un téléphone.
- `nsgotest.Measure()` tourne sur l'horloge réelle, pour mesurer la vitesse ; `app.Mark` étiquette les mesures et `nsgotest.ProcessMemory()` lit la mémoire.
- Dans une vue web, `page.SendInput(core.WebClick(...))` envoie de vrais clics et touches ; `Env.CanSendWebInput` dit ce que la plateforme prend en charge.

Placez les options de NSGo avant le dossier : `nsgo test -target web ./app`.

## Dessins sans fenêtre

`nsgotest.Render` transforme le dessin enregistré d'un canevas en image, sans fenêtre, pour comparer les pixels :

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` utilise les vraies métriques de texte du système sur ordinateur.
- `GPUReadPixels` lit les pixels d'une vue GPU ; le GPU logiciel est exact sur une architecture, prévoyez donc une petite tolérance entre machines.
- `nsgotest.NoGPU()` teste le repli sans GPU.
- `nsgotest.TranslateShader` vérifie qu'un shader compile pour chaque backend.

## Widgets et Live Activities

`nsgotest.Widgets(true)` enregistre ce que publie l'application ; `app.Widgets()` lit les chronologies. `nsgotest.LiveActivities(true)` enregistre les Live Activities ; `app.LiveActivities()` les lit. Passer `false` teste le cas indisponible.

## Rapports média

`app.Play(selector, core.VideoInfo{Duration: time.Second})` signale une vidéo chargée. `app.NowPlaying()` lit ce que l'application a publié dans les contrôles média du système, et `app.MediaCommand` lui envoie une commande.

## Tests TSX

Les fichiers `*.test.tsx` d'une application NSGo TSX tournent avec ses tests Go ; voir [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
