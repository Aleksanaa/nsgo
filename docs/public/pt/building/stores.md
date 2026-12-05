---
title: Lojas de apps
description: Compile pacotes de loja, publique no Google Play e no App Store Connect, escreva as fichas e entregue pacotes de recursos e depots do Steam.
group: Compilação e publicação
order: 85
---

## Pacotes de loja

`-channel store` (ou `updates.channel: store`) compila pacotes para as lojas, que cuidam das atualizações, em vez de instaladores:

| Alvo | Pacote |
| --- | --- |
| macOS | Um `.pkg` em sandbox para a Mac App Store |
| Windows | Um `.msix` para a Microsoft Store, que o assina |
| Linux | Um `.flatpak`, mais um manifesto para o Flathub |
| Android | Um App Bundle `.aab` para o Google Play, assinado com sua chave de upload |

Cada loja precisa de algumas configurações:

```yaml
macos:
  category: public.app-category.productivity  # LSApplicationCategoryType, which the Mac App Store requires
  # entitlements: { com.apple.security.files.downloads.read-write: true }  # beyond the network, the files the user picks and what apple.info explains
windows:
  store:                               # as Partner Center's Product identity lists them
    identity: 12345Example.Hello
    publisher: CN=00000000-0000-0000-0000-000000000000
    publisher_name: Example
  # device_capabilities: [microphone, webcam]  # the devices the app uses, which Windows asks the user for
linux:
  summary: Says hello                  # one line for software centers
  license: MIT                         # an SPDX expression; LicenseRef-proprietary by default
  # flatpak_runtime: "51"              # GNOME's runtime version
android:
  target_sdk: 36                       # the targetSdkVersion Google Play requires
sign:
  macos_profile: assets/MacAppStore.provisionprofile  # the Mac App Store's profile
  # installer: "3rd Party Mac Developer Installer: Example (ABCDE12345)"  # by default the keychain's of the profile's team
```

- O Google Play exige a API 36, o padrão.
- Assine o pacote de Mac com `sign.macos_profile`. Com widgets, adicione um `sign.widgets_profile` de macOS que compartilhe `apple.app_group`.
- `-target macos` escreve um `.pkg` universal; `-target android_arm64,android_x64` um `.aab` universal.
- Envie o `.msix` no Partner Center e o `.aab` no Play Console, ou publique como abaixo. Submeta `flatpak/<id>.yml` ao Flathub.

## Publicar no Google Play

Dê a uma conta de serviço acesso a releases no Play Console ([configuração](https://developers.google.com/android-publisher/getting_started)), e então:

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- As credenciais vêm de `NSGO_PLAY_SERVICE_ACCOUNT`, um arquivo de chave ou seu JSON, ou das Application Default Credentials do Google, como Workload Identity Federation na CI.
- `-track` é `internal`, `production` ou um teste fechado.
- `-rollout 0.1` inicia um lançamento gradual:

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

Gerencie o lançamento depois sem enviar de novo:

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## Fichas das lojas

Mantenha títulos, descrições, notas de versão e capturas de tela no repositório, em `store/`:

```text
store/
  listing.yaml              # version: 1, default_locale, app_store and google_play settings
  en-US/
    listing.yaml            # version: 1, title, subtitle, short_description, keywords, URLs, media
    description.md          # full description (optional file in place of YAML description)
    release_notes.md        # what's new (optional file in place of YAML release_notes)
    promotional_text.md     # App Store promotional text (optional file)
    screenshots/
  zh-Hans/
    listing.yaml
    description.md
    release_notes.md
    screenshots/
```

```sh
nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
nsgo publish -store play -track production -version-code 10400
```

`-dry-run` verifica tamanhos, idiomas e mídias sem enviar. O App Store Connect usa `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` e `NSGO_APP_STORE_ISSUER`, ou a chave de notarização.

### Conformidade com as lojas

Acompanhe os questionários de cada loja; um build de loja lembra você dos que ainda estão `false`:

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Preencha as respostas da Apple sobre [classificação etária](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating), [privacidade](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) e [criptografia](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation), a [Segurança dos dados](https://support.google.com/googleplay/android-developer/answer/10787469) do Google e o [Content Survey](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) da Steam. `apple.info.ITSAppUsesNonExemptEncryption` responde à pergunta de criptografia no build.

## App Store Connect

Assine um IPA de iOS com um perfil da App Store, ou um `.pkg` de macOS com sua identidade de instalador, e então envie:

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

A ferramenta verifica o número do build e informa o processamento para o TestFlight. Aumente `build_number` a cada envio. Submeta para revisão no App Store Connect.

Bom saber:

- Todo bundle Apple leva um manifesto de privacidade; `apple.privacy` adiciona as declarações do seu app.
- Efeitos de borda de rolagem e alguns desfoques de fundo usam APIs privadas do Core Animation, como os próprios controles da Apple; a revisão da App Store pode se opor.
- `apple.multiple_scenes: true` deixa usuários de iPad abrirem várias janelas do app.

## Pacotes de recursos das lojas

Recursos grandes podem ser baixados separados do app base, no Android e iOS:

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` chega com o app; `fast-follow` logo depois.
- Leia-os de uma goroutine com `mobile.AssetPackReady` e `mobile.OpenAssetPackFile`.
- O iOS precisa do Xcode 26, de um App Group e de `sign.asset_packs_profile`; envie os arquivos `.aar` com o IPA ([guia da Apple](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)).

## Depots do Steam

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Envie cada pasta `dist/<name>-<version>-<target>` para o seu depot. O Steam cuida das atualizações. Depots de Linux x64 trazem o GTK 4 para o Steam Linux Runtime; mantenha `nsgo-gtk/` ao lado do launcher. Para testes locais, defina `steam: {app_id: 480}` com o seu App ID.
