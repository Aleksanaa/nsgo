---
title: HarmonyOS
description: Compiler un aperçu HarmonyOS d’une app Go et signer son HAP.
group: Compilation et publication
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos` écrit `<name>-<version>-harmonyos.hap` dans `dist/releases`. Le moteur s'exécute en WebAssembly dans ArkWeb, et un hôte ArkTS dessine ce qu'il monte avec des vues ArkUI, de sorte que le texte, les champs, le défilement et les boîtes de dialogue soient ceux du système. Avec `hdc` dans `PATH`, `-run` installe le HAP sur l'appareil ou l'émulateur connecté et le démarre, et `nsgo test -target harmonyos` exécute les tests d'une application depuis un HAP non signé sur un émulateur sous une identité de paquet `.nsgotest` distincte, en supprimant ce HAP de test après l'exécution afin que l'application installée reste disponible.

Pour compiler l'hôte ArkTS à partir des modèles et utiliser l'`id` de l'application comme nom de paquet, placez `hvigorw` dans `PATH` et définissez `OHOS_BASE_SDK_HOME` sur un SDK OpenHarmony avec l'API 26 (`26.0.0`), la version SDK de compilation et de cible des modèles. `build.harmonyos_bundles` choisit `auto` (valeur par défaut), `exact` (qui requiert le SDK), ou `padded` (qui complète l'id à la longueur fixe de l'hôte validé dans le dépôt et ne requiert aucun SDK). Les tests cibles utilisent le même réglage et affichent l'hôte empaqueté. `harmonyos.permissions` liste les noms `ohos.permission` demandés par l'application, tels que `MICROPHONE` et `CAMERA`, et `widget.title` indique ce qu'affiche sa carte sur l'écran d'accueil.

HarmonyOS est un aperçu. Les émulateurs peuvent installer des HAP non signés. [Les notes d'architecture](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) dressent la liste des fonctionnalités ArkUI rendues par l'aperçu.

## HAP signés

Définissez `harmonyos.signing` pour signer un HAP avec vos éléments AppGallery Connect. Une installation directe sur un téléphone Huawei nécessite un certificat de débogage et un profil pour cet appareil. Utilisez les éléments de publication pour la distribution. [Guide de signature Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Les chemins sont relatifs à `nsgo.yaml`. Définissez `NSGO_HARMONY_KEYSTORE_PASSWORD` et `NSGO_HARMONY_KEY_PASSWORD` dans l'environnement. La signature utilise `hap-sign-tool.jar` du SDK et Java depuis `JAVA_HOME` ou `PATH`. La compilation conserve l'`id` exact de l'application pour correspondre au profil ; la signature requiert donc le SDK et `hvigorw` même en mode `auto`. `go tool nsgo doctor`, exécuté dans le répertoire de l'application, vérifie la configuration de signature et le nom de paquet du profil sans mots de passe. `build -run` transmet à `hdc` le HAP signé.
