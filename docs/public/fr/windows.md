---
title: Fenêtres et panneaux
description: Dimensionner, placer et superposer les fenêtres de bureau, ouvrir des panneaux et des icônes de zone de notification, enregistrer des raccourcis globaux et lire le pointeur, les écrans et le plein écran.
group: Fonctionnalités plateforme
order: 65
---

## Taille et position

`desktop.SetWindowConstraints` limite la taille du contenu et contrôle le redimensionnement, la réduction et l’agrandissement ; définissez `WindowOptions.Constraints` à l’ouverture d’une fenêtre ou utilisez `nsgo.WindowConstraints` pour la fenêtre principale. Linux applique les maximums non fixes sur X11 et retire les boutons de réduction et d’agrandissement interdits de la barre de titre native de GTK sur X11 et Wayland. Wayland ne prend actuellement en charge les tailles fixes que pour une borne supérieure.

Sur macOS, Windows et Linux, les redimensionnements sur ordinateur de bureau attendent jusqu’à 16 ms la nouvelle disposition avant de dessiner. Gardez les calculs réactifs et les gestionnaires d’événements rapides pour que la disposition puisse tenir ce délai ; effectuez les E/S lentes dans une goroutine et publiez les résultats via `cx.Post`. Une application occupée continue de se redimensionner et affiche sa disposition lorsqu’elle a rattrapé son retard.

`desktop.SetWindowFrame` déplace une fenêtre lorsque `WindowFrame.Move` est vrai, en utilisant `X` et `Y` en points depuis le coin supérieur gauche de l’écran principal. Les dimensions non définies conservent leur taille actuelle. Vérifiez `desktop.CanPlaceWindows` : macOS, Windows et Linux sur X11 prennent en charge le positionnement ; une fenêtre de premier niveau Wayland ordinaire conserve la position choisie par le compositeur. `desktop.Frame` suit la position de la fenêtre native sur ces ordinateurs de bureau.

Sur macOS et Windows, `WindowFrame{Animated: true}` amène en douceur un panneau visible vers son nouveau cadre, y compris la taille d’un panneau ancré. Les panneaux masqués et la réduction des animations appliquent immédiatement le nouveau cadre. Les fenêtres macOS ordinaires utilisent l’animation d’AppKit.

`desktop.SetWindowLevel` fait flotter une fenêtre au-dessus des autres, et `desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` ou `WindowOptions.Workspaces` la garde sur tous les espaces de travail, comme le sont un animal de compagnie de bureau, un affichage tête haute ou un minuteur : sur macOS sur chaque Space et au-dessus des espaces plein écran des autres applications, hors de Cmd-`, et sur Linux sur chaque bureau virtuel d’un gestionnaire de fenêtres X11. Windows et Wayland la laissent sur celui où elle s’est ouverte, et `desktop.CanSetWindowWorkspaces` indique si cela prend effet : vrai sur macOS et sous un gestionnaire de fenêtres X11 qui prend en charge `_NET_WM_DESKTOP`. Une fenêtre principale passe sur tous les espaces de travail en appelant `desktop.SetWindowWorkspaces` depuis son contenu. Dans les tests, `nsgotest.App.Window` liste les demandes, et `nsgotest.Environment` définit `CanSetWindowWorkspaces`.

Définissez `desktop.WindowOptions.Parent` sur une fenêtre ouverte de l’application pour fermer les deux lorsque la fenêtre parente se ferme. Sur les ordinateurs de bureau, la fenêtre enfant reste au-dessus de sa parente et la suit lorsqu’elle se masque ou se réduit ; une fenêtre enfant masquée explicitement reste masquée lorsque la parente revient. Sur macOS, elle se centre aussi sur sa parente lorsque `Frame` n’est pas défini et la suit en plein écran.

`WindowOptions.NoShadow` et `desktop.SetWindowShadow(cx, false)` retirent aussi l’ombre d’une fenêtre Windows dont la barre de titre est masquée, qui dessine son propre habillage ; une fenêtre dotée de la barre de titre du système conserve son cadre et son ombre, tout comme une fenêtre Linux que décore son gestionnaire de fenêtres, où `NoShadow` n’efface que l’ombre des décorations propres à GTK.

## Barres de titre

Avec `desktop.TitleBarHidden`, Windows et Linux proposent le menu de l’application sous forme de menu contextuel lorsque Alt est pressé et relâché seul, ou avec F10. Alt avec la première lettre ou le premier chiffre d’un libellé de premier niveau ouvre ce sous-menu ou choisit cette commande, dans l’écriture du libellé. Les liaisons de l’application conservent leurs touches ; Maj+F10 reste la touche du menu contextuel, et les autres combinaisons avec Alt restent au système. Échap ferme le menu contextuel et restaure le focus clavier.

## Fenêtres traversées par le pointeur

`desktop.SetWindowPointerEvents` laisse passer le pointeur à travers une fenêtre vers les fenêtres situées dessous, de n’importe quelle application : `WindowPointerNone` partout, comme le fait un affichage tête haute, et `WindowPointerPainted` partout où aucune vue ne dessine quelque chose ni n’écoute le pointeur, comme autour d’un animal de compagnie de bureau qui reçoit encore les appuis, les glissements et les clics droits sur lui-même ; la barre de titre que dessine le système compte comme rien de dessiné. `WindowOptions.PointerEvents` et `PanelOptions.PointerEvents` ouvrent une fenêtre ainsi. Une région `Desktop.WindowDrag` fait toujours glisser la fenêtre à l’intérieur d’un ancêtre pressable ; un contrôle pressable ou d’édition plus proche conserve sa propre saisie au lieu de faire glisser la fenêtre. Une fenêtre qui ne reçoit pas le pointeur n’entend aucun appui : l’application le lui rend donc depuis un raccourci, une icône de la zone de notification ou une autre fenêtre. Le code que détient un `Access` a besoin de `core.AccessOverlay`.

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

Sur macOS et Windows, une image dans une fenêtre en mode peint peut définir `Image.HitTestAlpha` à une valeur supérieure à 0 et au plus égale à 1. Par exemple, 0.5 reçoit le pointeur sur les pixels de l’image opaques au moins à moitié. Le seuil s’applique aussi à l’`OnPress` de l’image. Un fond ou une bordure de vue compte toujours comme peint. Zéro utilise toute la vue de l’image, de même que les images sur Linux.

Dans une fenêtre macOS en mode peint, `Video.HitTestAlpha` applique le même seuil aux trames vidéo décodées. Cela fonctionne avec `Controls` désactivé et une piste vidéo non transformée, comme du HEVC avec alpha pour un animal de compagnie de bureau. Zéro, une trame indisponible et les autres hôtes de bureau utilisent les limites de la vue vidéo.

## Panneaux

`desktop.OpenPanel` ouvre un panneau tel que ceux qu’affichent un tel raccourci ou une icône de la zone de notification : une fenêtre sans bordure au-dessus des autres. Comme `desktop.OpenWindow`, `desktop.NewTray`, `mobile.OpenOverlay`, `audio.NewPlayer`, `audio.LoadSound` et `core.NewHolder`, il appartient directement au `cx` que vous passez plutôt qu’au propriétaire du gestionnaire en cours d’exécution, de sorte que passer la portée de l’application depuis l’`OnPress` d’un bouton maintient la fenêtre, le panneau ou le lecteur en vie après la disparition de la portée de ce bouton ; les primitives réactives (`Effect`, `Cleanup`, `AfterFunc`, `OnKey`) appartiennent au contraire au propriétaire en cours, que `cx.Run` change. Une carte contextuelle se dessine elle-même sur un panneau avec `Transparent`, qui n’a ni fond, ni cadre, ni ombre propres, de sorte que seuls les coins arrondis et la `BoxShadow` de la carte s’affichent, avec de la place pour l’ombre à l’intérieur du panneau ; `FitContent` dimensionne le panneau d’après son contenu, jusqu’à `Width` et `Height`, avant son premier affichage et à mesure que le contenu change. `desktop.Transparent` indique si le panneau ne dessine désormais rien de lui-même, comme pour une fenêtre transparente, là où `desktop.CanMakeWindowsTransparent` indique seulement si une fenêtre pourrait l’être : là où c’est faux, comme sur Linux sans compositeur, donnez un fond au contenu.

Sur macOS, un panneau sans `Transparent` utilise des coins carrés lorsque l’une de ses dimensions est inférieure à 24 points et restaure ses coins arrondis aux tailles normales.

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock` maintient un panneau centré le long du bord utilisable d’un écran à travers `Show`, `Focus`, `Toggle` et les redimensionnements du contenu. Définissez `Edge` sur `core.PlaceTop`, `PlaceBottom`, `PlaceLeft` ou `PlaceRight`, `Display` sur un identifiant de `Env.Displays` (vide pour l’écran principal), et `Margin` sur la distance à ce bord en points. Un panneau ancré ne peut pas utiliser `ShowAt` ni `MoveTo` ; `SetWindowFrame` ne change que sa taille. Une icône de la zone de notification l’affiche à son point d’ancrage plutôt que sous l’icône.

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` signale la prise en charge de l’ancrage séparément du placement arbitraire des fenêtres. macOS, Windows et X11 la prennent en charge ; Wayland a besoin de la bibliothèque d’exécution facultative `libgtk4-layer-shell.so.0` et d’un compositeur implémentant `zwlr_layer_shell_v1`. NSGo charge cette bibliothèque avant GTK ; un hôte d’intégration qui a déjà chargé Wayland doit précharger gtk4-layer-shell avant de démarrer l’hôte. Une bibliothèque, un protocole ou un écran sélectionné manquant laisse le panneau masqué et appelle `OnPlacementError`. Un ancrage Wayland utilise la couche supérieure sans réserver d’espace de travail : `NoActivate` laisse le clavier à la fenêtre actuelle, tandis qu’un panneau sans cette option prend le focus clavier exclusif jusqu’à ce qu’il soit masqué. Les fenêtres Wayland ordinaires conservent leur placement habituel par le compositeur.

## Icônes de zone de notification

`desktop.NewTray` peut dessiner une icône vivante avec `TrayOptions.View` sur macOS, Windows et Linux. Windows ajuste le rendu transparent de la vue à la taille d’icône de la zone de notification, et Linux le dessine aux tailles d’icône des hôtes StatusNotifierItem comme KDE Plasma et l’extension AppIndicator de GNOME ; tous deux le mettent à jour lorsque la vue change ou qu’une image finit de se charger. Utilisez `TrayOptions.OnClick`, `Panel` et `Menu` pour ses actions.

`desktop.NewTray` affiche `TrayOptions.Title` à côté de son image ou de sa vue dessinée sur macOS. Pour un menu contextuel personnalisé, lisez `tray.ClickBounds()` dans `OnClick` ou `Menu` et passez le rectangle disponible à `panel.ShowAt(bounds, core.PlaceBottom)`. Il utilise les mêmes points d’écran que `Env.Displays` et inclut le titre. Les limites ne sont pas disponibles avant le premier clic, après la suppression, sur Linux, et lorsque le shell Windows ne peut pas les fournir. Chaque clic remplace les limites précédentes, de sorte qu’un résultat indisponible ne réutilise jamais un ancien rectangle. Définir `TrayOptions.Panel` conserve plutôt le comportement intégré d’affichage ou de masquage au clic.

## Raccourcis globaux

`desktop.RegisterHotKey` lie un raccourci global, qui fonctionne quelle que soit l’application au premier plan, sur macOS, sur Linux et dans une application Windows exécutée avec `nsgo.Run(App)`. Le `State` de son handle indique si le système l’a pris : `HotKeyPending` jusqu’à sa réponse, puis `HotKeyRegistered`, `HotKeyTaken` lorsqu’un autre enregistrement détient la combinaison, ou `HotKeyUnsupported` pour une touche ou une plateforme sans raccourcis globaux, de sorte qu’un enregistreur de raccourcis puisse demander une autre combinaison. Sur macOS, une combinaison n’est considérée comme prise que lorsque l’application la détient déjà ou qu’une autre application l’a enregistrée de manière exclusive. Sur Wayland, le compositeur demande à l’utilisateur de lier le raccourci : il est enregistré une fois que l’utilisateur l’a fait, et pris lorsque l’utilisateur ou le compositeur l’écarte. Dans les tests, `nsgotest.HotKeyTaken` et `nsgotest.HotKeyUnsupported` font répondre ainsi les combinaisons.

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## Le pointeur et le temps d’inactivité

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` lit la position du pointeur même en dehors des fenêtres de l’application sur macOS, Windows et X11. Il prend un échantillon par appel. Le point est dans les mêmes coordonnées d’écran que `desktop.Monitors(cx)` et `Window.ShowAt`. Sur Wayland et les autres cibles non prises en charge, ou si la portée n’a pas `core.AccessCursorPoint`, `available` vaut false.

## Plein écran

`desktop.SetFullScreen(cx, true, displayID)` remplit l’écran désigné par `cx.Env().Displays()` sur macOS, Windows et Linux. Omettez l’identifiant pour utiliser l’écran actuel de la fenêtre. Un identifiant inconnu laisse la fenêtre là où elle est. Répéter la même demande n’a aucun effet. `desktop.SetFullScreen(cx, false)` quitte le plein écran et restaure le cadre précédent de la fenêtre. Sur le web, entrez depuis un gestionnaire d’appui. Le navigateur choisit l’écran, et `cx.Env().FullScreen()` suit l’entrée et la sortie, y compris par Échap.

## Écrans

`cx.Env().Display()` renvoie la `core.DisplayInfo` actuelle de la fenêtre et met à jour les liaisons lorsque la fenêtre passe sur un autre écran. `cx.Env().Displays()` liste les écrans que signale la plateforme. `RefreshRate` et `MaxRefreshRate` sont en Hz, zéro signifiant une fréquence indisponible. iOS signale le maximum de la dalle. HarmonyOS signale l’écran de la fenêtre, sa fréquence actuelle et sa fréquence maximale prise en charge. Le web signale l’écran actuel et marque sa mesure par rappel de trame avec `RefreshRateEstimated`. Dans les tests, définissez `Displays` et `DisplayID` via `nsgotest.Environment`.
