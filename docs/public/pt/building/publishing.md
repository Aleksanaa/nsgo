---
title: Publicação e atualizações
description: Publique no GitHub e no itch.io, e deixe os apps se atualizarem por canais e lançamentos graduais.
group: Compilação e publicação
order: 86
---

## Publicar no GitHub

Um build de desktop escreve `install.sh` e `install.ps1` em `dist/releases`, que instalam a partir do repositório GitHub de `release.github`, ou do remoto Git `origin`. Envie os arquivos do release:

```sh
gh release create v1.2.0 dist/releases/*.*
```

Os usuários então instalam ou atualizam com uma linha, que o build mostra:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Os scripts verificam os checksums e usam a imagem de disco, o gerenciador de pacotes do Linux ou o instalador silencioso do Windows. `HELLO_VERSION=1.1.0` (o nome do seu app em maiúsculas) escolhe um release.

## Publicar no itch.io

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Com `BUTLER_API_KEY` definido, compile e envie:

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

Depois do primeiro envio web, defina o tipo de jogo como HTML no itch.io ([Butler](https://itch.io/docs/butler/pushing.html)).

## Atualizações

`updates` faz o app se atualizar sozinho, do jeito de cada plataforma:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. Execute `nsgo keygen`. Faça commit da chave pública como `updates.key`; guarde a secreta em `NSGO_UPDATES_KEY` onde os releases são compilados, como um secret de CI.
2. Cada build direto assina seus instaladores e escreve `appcast-<target>.xml`, um feed do [Sparkle](https://sparkle-project.org). Envie-os com os instaladores.
3. `-release-notes notes.md` adiciona notas de versão ao aviso de atualização.

| Plataforma | Como atualiza |
| --- | --- |
| macOS | O Sparkle baixa, verifica e instala a nova imagem de disco; o menu do app ganha Buscar Atualizações… |
| Windows | O WinSparkle executa o novo instalador em silêncio |
| Linux, Android | O app baixa e verifica o pacote, e o instala com o consentimento do usuário |
| iOS | A App Store o atualiza |
| Web | `updater.Check` oferece recarregar uma nova versão |

### Canais de release e lançamentos graduais

- `-release-channel beta` oferece um release só aos usuários que aderiram com `updater.SetChannel(cx, "beta")`. Mantenha um `feed` que junte os itens dos canais.
- `-phased-rollout 24h` alcança mais um sétimo dos usuários a cada dia; uma verificação manual o recebe na hora. O Windows não tem lançamentos graduais.

### Canais

O canal decide quem atualiza o app. `-channel` substitui `updates.channel`:

| Canal | Para | Atualizações |
| --- | --- | --- |
| `direct` | GitHub, seu site, Homebrew e winget | O app se atualiza sozinho |
| `store` | Lojas de apps e Flathub | A loja ([pacotes de loja](stores.md)) |
| `steam` | Steam | O Steam ([depots](stores.md#depots-do-steam)) |
| `none` | Distribuições Linux e reempacotadores | Nada |

Nunca envie um build direto para uma loja. Releases diretos também escrevem um cask do Homebrew e um manifesto do winget em `dist/releases`. Um app instalado por uma loja, Flatpak ou TestFlight deixa as atualizações com eles.

### Verificar pelo app

- `updater.Check(cx)` verifica agora, como o item de menu; `updater.CheckInBackground(cx)` só avisa quando há novidade; `updater.CheckDaily(cx)` no máximo uma vez por dia.
- `updater.Status(cx)` acompanha o estado, incluindo o progresso do download no Linux e Android.
- `updater.SetAutomaticChecks` e `updater.SetChannel` guardam as escolhas do usuário.
- `updater.CapabilityOf(cx)` diz como esta cópia se atualiza, sem requisição de rede.

Builds de desenvolvimento nunca se atualizam.
