---
title: Services de la plateforme
description: Alertes, presse-papiers, ouverture de liens et de fichiers, icônes de menu, cycle de vie de l’app, batterie, orientation et gestes système.
group: Fonctionnalités plateforme
order: 64
---

## Alertes et presse-papiers

`cx.ShowAlert` affiche l’alerte ou la feuille d’actions de la plateforme. Ses `Actions` reviennent par indice, et un rôle dessine les boutons d’annulation et de destruction à la manière de la plateforme. Sur macOS, les alertes et les sélecteurs de fichiers utilisent une feuille tant que leur fenêtre est visible. Une fenêtre masquée, réduite ou hors écran, ou une application de barre des menus sans fenêtre, ouvre plutôt la boîte de dialogue séparément. Fermer la fenêtre à l’origine de la demande annule ses boîtes de dialogue.

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

`SetClipboard` écrit du texte et `SetClipboardImage` une image. `ReadClipboard`, `ReadClipboardImage` et `ReadClipboardFiles` répondent de manière asynchrone, et `HasClipboardText` et `HasClipboardImage` lisent le contenu du presse-papiers sans avis de collage. `core.FileFromURL` ouvre sous forme de `core.File` les URL que donnent `ReadClipboardFiles` et `View.OnFileDrop` : les URL `file:` et, sur le web, les URL `blob:`.

tvOS n’a pas de presse-papiers public. Les écritures dans le presse-papiers sont ignorées, les lectures ne renvoient aucun contenu et les tests de présence renvoient false.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

Sur macOS et Windows, `ReadClipboardItems` donne un instantané de toutes les représentations en octets disponibles, jusqu’à 48 Mio. Chaque élément porte des valeurs `ClipboardRepresentation` ordonnées, avec un `Type` natif et ses `Data` brutes, y compris les formats de simple présence dont les données sont vides. `ClipboardFormats` liste les noms de formats natifs sans copier leur contenu. Pour restaurer un instantané, passez-le à `WriteClipboardItems` avec un rappel facultatif qui reçoit l’erreur d’écriture. Une tranche vide efface le presse-papiers. Comparez l’égalité des valeurs de `ClipboardChangeCount` pour détecter une nouvelle copie, y compris lorsque le texte copié est identique.

macOS conserve les limites des éléments et les noms de types du presse-papiers. Windows utilise un seul élément et préserve les noms Win32 adossés à des octets, tels que `CF_HDROP`, et les formats enregistrés, tels que `Rich Text Format`. À l’écriture, il combine les éléments de formats distincts et utilise un octet nul pour un contenu vide. Les handles GDI, les formats à affichage par le propriétaire et les identifiants numériques de formats privés sont omis. Sur les autres plateformes, les rappels de lecture et d’écriture reçoivent `CodeUnavailable` et le rappel du compteur reçoit `-1`.

## Ouvrir des liens et des fichiers

`cx.OpenURL` ouvre une URL dans le navigateur ou l’application du système, et `core.CheckURL` indique ce qu’il refuse : l’absence de schéma, plus de 16 Kio, les espaces, une adresse web sans hôte, ainsi que `javascript:`, `data:`, `blob:`, `file:`, `about:` et `asset:`.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` ouvre un fichier que possède l’application dans l’application associée à son type, et `cx.Share` affiche la feuille de partage du système pour des fichiers, du texte ou les deux sur macOS, iOS, Android, Windows, Linux (via le portail de bureau ou le gestionnaire de fichiers) et le web (`navigator.share`). Un `core.SharedFile` est un chemin sur le disque — ou, pour `Share` sur le web et partout où un fichier est tenu en mémoire, ses octets `Data` — avec le nom et le type que voit l’autre application. Sur les ordinateurs de bureau, `desktop.RevealFile` affiche un fichier ou un dossier sélectionné dans le Finder, l’Explorateur ou le gestionnaire de fichiers, et `desktop.TrashFile` le déplace vers la Corbeille ; il ne supprime jamais définitivement, et répond `core.ErrNoTrash` en laissant l’élément en place lorsque le volume n’a pas de corbeille ou que la corbeille ne le conserverait pas, comme un fichier plus grand que la Corbeille de Windows.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` reçoit du texte et des fichiers pour [`android.share_types`](building/integration.md#partages-entrants-sous-android) ou [`apple.share_types`](building/integration.md#partages-entrants-sous-ios). Les partages Android peuvent démarrer l’application ; iOS les met en file d’attente dans un App Group jusqu’à ce que l’application soit active ou que l’utilisateur l’ouvre la prochaine fois. Les partages en attente attendent le premier gestionnaire. iOS conserve le lot de la boîte de réception jusqu’au retour du rappel ; la livraison a lieu au moins une fois, même à travers la fin d’un processus. Le texte arrive dans `Text`, et les fichiers arrivent sous forme de copies lisibles en cache avec `Path`, `Name` et `MIME`. Déplacez ou copiez un fichier vers un stockage persistant s’il doit survivre au cache.

`desktop.LookUp` affiche le panneau de dictionnaire du système pour un texte, comme le fait un toucher à trois doigts sur macOS, dessiné au-dessus d’un cadre dans une vue : le texte et le cadre d’une sélection, avec la `Ref` de sa vue `Selectable`. `desktop.CanLookUp` indique s’il le peut, dans une fenêtre sur macOS ; Windows, Linux et le web n’ont pas ce panneau. Dans les tests, `nsgotest.App.LookUps` liste les panneaux affichés lorsque `nsgotest.Environment` définit `CanLookUp`.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` demande des aperçus de fichiers, à partir d’un indice, et met à jour les fichiers lorsqu’il est rappelé pendant que le panneau est ouvert. `desktop.CanQuickLook` indique la disponibilité dans une fenêtre propre à l’application sur macOS et Windows, et sur Linux lorsque la session expose le service D-Bus de GNOME Sushi, en cours d’exécution ou activable. Windows utilise le gestionnaire d’aperçu enregistré pour le type de fichier ; les formats pris en charge dépendent des gestionnaires ou de l’afficheur installés. Un résultat true signifie que la plateforme a été sollicitée, pas qu’elle a affiché le fichier.

Espace ou Échap ferme le panneau. Les touches fléchées sélectionnent les fichiers de la demande sur Windows et, sur X11, dans les versions de Sushi qui signalent la sélection et la fenêtre propriétaire. Sur Wayland, Linux ouvre actuellement un aperçu sans fenêtre parente ; la fermeture automatique avec la fenêtre propriétaire et la sélection par les flèches ne sont pas disponibles. Les afficheurs propres à KDE et le web ne sont pas pris en charge.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## Icônes des menus natifs

`desktop.MenuItem.Icon` affiche une icône à côté d’un élément dans les menus de l’application, du Dock, de la zone de notification et les menus contextuels sur macOS, Windows et Linux. Un `desktop.MenuIcon` prend une icône vectorielle analysée (`SVG`, comme `lucide.Folder()`), des octets d’image encodée (`Data`, PNG, JPEG, GIF, WebP ou SVG) ou une `core.ImageSource` locale, de ressource ou de pixels (`Source`). Définir `Template` teinte une image monochrome avec la couleur du texte du menu, en suivant l’apparence claire ou sombre (et l’état de surbrillance sur macOS) ; les icônes `SVG` monochromes sont traitées par défaut comme des modèles.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

Les icônes se chargent de façon synchrone depuis des sources locales ; les URL distantes et les images invalides laissent l’élément sans icône. Les libellés de menu, les raccourcis et les indicateurs de case à cocher ou de bouton radio conservent leur comportement natif.

Dans les tests, `nsgotest.MenuItem.Icon` enregistre l’icône de chaque élément dans `app.Menu`, `app.DockMenu` et `app.PopupMenu`.

## Cycle de vie et appareil

`cx.Env().Lifecycle()` indique si l’application est active, inactive ou en arrière-plan : sur les ordinateurs de bureau, la fenêtre dans laquelle se trouve `cx`, de sorte que le contenu d’une fenêtre réduite puisse se mettre en pause pendant qu’une autre fenêtre s’affiche, et dans la portée propre de l’application, toutes ses fenêtres ensemble. `desktop.Minimized(cx)` indique si cette fenêtre est réduite, et `desktop.FrontmostApp(cx)` quelle application est au premier plan sur le bureau, l’application elle-même comprise, et si sa fenêtre est en plein écran, comme la suit un animal de compagnie de bureau ou un outil de suivi du temps ; `desktop.CanReadFrontmostApp(cx)` indique si elle est suivie, sur macOS, Windows, X11 et les compositeurs Wayland pris en charge. `cx.OnQuit` fait le ménage à la fermeture, quelle qu’en soit la manière, avec 200 ms pour son travail. `desktop.OnQuitRequest` peut annuler ou différer un élément de menu Quitter sur ordinateur de bureau ou `desktop.RequestQuit(cx)`. Sur macOS, Windows et Linux, il s’exécute aussi après `OnClosing` lorsque la fermeture d’une fenêtre mettrait fin à l’application. `desktop.RequestRestart(cx)` interroge les mêmes gestionnaires avant de redémarrer ; `desktop.Restart(cx)` reste immédiat. Les relances par le programme de mise à jour sur Linux et Windows les interrogent aussi, de sorte qu’un enregistrement puisse les annuler ou les différer. Lorsque le système signale une fermeture de session, un redémarrage ou un arrêt, `q.Forced()` est vrai et l’application passe par `OnQuit`. Vérifiez `Forced()` avant de demander une décision à l’utilisateur. `cx.SetAppearance` force le mode clair ou sombre, `cx.SetLocale` choisit la langue, `cx.OnKey` lie un raccourci clavier, qui reste inactif tant que ce qu’affiche son propriétaire est masqué ou sous une boîte de dialogue, sauf si `core.KeyOptions{OverModals: true}` le maintient, qui prend sa touche avant le menu de l’application, sauf si `YieldsToMenu` la laisse à un élément de menu activé prenant le même raccourci là où se trouve le focus (tant qu’un champ texte ou une vue web a le focus, un élément `MenuNotEditing` laisse sa touche à la liaison et retient la touche des éléments suivants ayant le même raccourci, et le menu de Linux ne prend aucune touche pressée sans Ctrl, Alt ou une touche logo, de sorte que la liaison y conserve une telle touche), qui fonctionne dans la fenêtre où se trouve `cx`, sauf si `AllSurfaces` le lie dans toutes les fenêtres et tous les panneaux de l’application, y compris ceux ouverts plus tard, pour un raccourci valable dans toute l’application, qui reste alors inactif dans chacun d’eux tant que ce qu’affiche son propriétaire est masqué dans la fenêtre où il est lié, et qui laisse à un contrôle ayant le focus les touches qu’il utilise, à un bouton sa touche Entrée et sa barre d’espace, et à un curseur, une barre d’onglets ou un groupe de boutons radio ses flèches, sauf s’il est lié avec `core.KeyAlways` ou `core.KeyNotEditing` ; `cx.OnOpenFiles` reçoit les documents ouverts sur macOS, Windows, Linux et iOS. iOS importe les fichiers ordinaires dans un stockage temporaire appartenant à l’application ; déplacez-les vers `cx.DataDir()` pour les conserver. Sur macOS, fermer la fenêtre qui fournissait le menu de l’application restaure le menu de la fenêtre restante la plus récente, ou le menu par défaut lorsqu’il n’en reste aucune.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

Sur Wayland, le suivi de l’application au premier plan exige la version 2 ou ultérieure du protocole wlr foreign-toplevel du compositeur ; les autres compositeurs signalent `CanReadFrontmostApp` à false. Son identifiant est l’identifiant d’application Wayland, son nom provient de l’entrée de bureau lorsqu’elle est disponible, et son PID vaut 0. Les applications Windows empaquetées utilisent leur AUMID au lieu d’un chemin d’hôte de cadre. macOS suit l’état de présentation plein écran d’AppKit plutôt que de le déduire de la taille de la fenêtre.

`cx.Env().DeviceName()` est le nom que l’utilisateur a donné à l’appareil, et `cx.Env().DeviceModel()` son modèle matériel, tel que `Mac15,7`, `iPhone15,2` ou `Google Pixel 8`, afin qu’une application puisse distinguer deux appareils appairés. macOS, Android, Windows et Linux donnent les deux ; iOS donne le modèle, et le nom seulement à une application dotée de l’entitlement d’Apple pour le nom d’appareil attribué par l’utilisateur. watchOS donne son identifiant matériel, HarmonyOS son nom commercial ou son modèle de produit, et les mini-programmes la marque et le modèle de la plateforme ; ces cibles laissent vide le nom attribué par l’utilisateur. Le web ne donne ni l’un ni l’autre. Les tests les définissent avec `nsgotest.Environment`.

`cx.Env().ThermalState()` signale `core.ThermalNominal`, `ThermalFair`, `ThermalSerious` ou `ThermalCritical` sur les plateformes Apple et Android API 29 ou ultérieure. `cx.Env().LowPowerMode()` signale `core.LowPowerOn` ou `LowPowerOff` sur les plateformes Apple, Android, Windows et les sessions Linux avec power-profiles-daemon. Là où le système ne donne aucune valeur, les lectures renvoient `ThermalUnknown` et `LowPowerUnknown`. Chaque lecture suit les changements indépendamment, de sorte qu’une application puisse ajuster sa charge de travail pendant qu’elle s’exécute. Dans les tests, définissez `ThermalState` et `LowPowerMode` sur `core.Environment` via `nsgotest.Environment` ou `app.SetEnvironment`.

## Garder l’écran allumé

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` maintient l’écran allumé jusqu’à ce que la fonction de libération renvoyée s’exécute ou que la portée courante soit libérée. Sur Android, le maintien s’applique tant que l’application est visible. Sur le web, il fonctionne dans un contexte sécurisé prenant en charge Screen Wake Lock, et la page redemande le verrou lorsqu’elle redevient visible. Safari peut exiger un appui ou une touche avant d’accorder la première demande. Les maintiens portant uniquement sur l’ordinateur n’ont aucun effet sur ces deux plateformes.

## Orientation de l’interface

Appelez `cx.RequestOrientation(core.OrientationLandscape)` dans la portée d’un lecteur plein écran pour demander le mode paysage à iOS, Android, HarmonyOS ou au navigateur. La dernière demande dont la portée est vivante prend effet. Lorsque cette portée se termine, la demande précédente reprend ou l’application revient à sa politique d’orientation habituelle.

Sur iOS 16 et versions ultérieures, la demande peut faire pivoter l’interface immédiatement. Sur les versions antérieures d’iOS, elle restreint la prochaine rotation du système. Les `IOS.SupportedOrientations` d’une fenêtre modale présentée ont la priorité. Sur Android et HarmonyOS, un mélange de directions portrait et paysage que le système ne peut pas représenter est réduit à une seule direction autorisée, en privilégiant celle déjà affichée. Android peut ignorer les demandes d’orientation en mode grand écran ou multifenêtre.

Dans une application web, appelez `desktop.ToggleFullScreen(cx)` depuis un gestionnaire d’appui qui ouvre la portée du lecteur. Le navigateur passe en plein écran à partir de l’appui, puis NSGo applique la demande d’orientation du lecteur. Quitter le plein écran libère le verrouillage. La console du navigateur signale les opérations non prises en charge et les refus.

`nsgotest.App.Orientation` enregistre le dernier masque demandé, zéro correspondant à la politique d’orientation habituelle.

## Gestes système sur les bords

Un jeu dont les commandes tactiles se trouvent au bord de l’écran peut appeler `mobile.DeferSystemGestures` pendant que les commandes sont actives. Utilisez la fonction renvoyée pour libérer la demande plus tôt. Elle prend aussi fin lorsque sa portée est nettoyée. Les demandes de plusieurs portées dans la même fenêtre se combinent.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS utilise les bords physiques de l’écran. Android 10 et versions ultérieures utilisent des rectangles en points de surface mesurés depuis le coin supérieur gauche. Limitez les rectangles aux abords des commandes qui en ont besoin. Android réserve son geste d’accueil et plafonne la zone qu’une application peut exclure du geste Retour. `nsgotest.App.SystemGestures` donne aux tests la demande combinée actuelle sur leur surface principale. Utilisez `Surface.SystemGestures()` pour une autre fenêtre.

## Surcouches sur Android

`mobile.OpenOverlay` affiche une vue de l’application au-dessus des autres applications sur Android, un arbre qui lui est propre et qui partage les signaux de l’application, et un service de premier plan maintient l’application en marche pendant son affichage. L’application liste `SYSTEM_ALERT_WINDOW` sous `android.permissions`, et l’utilisateur l’accorde dans les réglages du système, qu’ouvre `mobile.RequestOverlayPermission` ; sans elle, la surcouche se termine aussitôt et `OnEnd` apprend pourquoi. Elle reçoit les touchers mais laisse les touches et les touchers alentour à l’application au premier plan, sauf si elle est `Focusable` ou `Passive`, et se déplace avec `desktop.SetWindowFrame` depuis son contenu. Les autres plateformes n’en ouvrent aucune.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## Pour aller plus loin

- [Notifications](notifications.md) : autorisation, badges et appuis.
- [Formulaires](forms.md) : champs texte et clavier.
- [Intégration](embedding.md) : les services qu’une application hôte fournit à l’application qu’elle intègre.
- [Compilation et distribution](building/index.md) : les autorisations et les fichiers dont un paquet a besoin.
