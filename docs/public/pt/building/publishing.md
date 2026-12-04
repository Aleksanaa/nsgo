---
title: Publicação e atualizações
description: Publique no GitHub e no itch.io e deixe os apps se atualizarem por canais de lançamento e lançamentos graduais.
group: Compilação e publicação
order: 36
---

## Publicar no GitHub

Quando a compilação possui um alvo macOS, Windows ou Linux, `dist/releases` também contém `install.sh` e `install.ps1`, que instalam o aplicativo a partir dos lançamentos do repositório GitHub nomeado por `release.github`, ou então daquele em que está o remoto `origin` do Git do aplicativo; sem nenhum dos dois, `build` não grava nenhum e avisa. Envie seus arquivos — o nível superior sem `miniprogram/` — para o lançamento com a tag `v<version>` (`release.tag_prefix` substitui `v`; os scripts codificam caracteres de URL reservados nesse prefixo):

```sh
gh release create v1.2.0 dist/releases/*.*
```

Os usuários então instalam ou atualizam o aplicativo com uma linha, que a compilação imprime:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

No macOS, o script copia o aplicativo da imagem de disco para `/Applications`, ou `~/Applications` quando não pode escrever lá; no Linux, instala o pacote Arch com `pacman`, ou o pacote Debian com `apt-get` ou `dpkg`, via `sudo`; no Windows, executa o instalador silenciosamente, o qual instala onde o aplicativo já está. Cada um verifica o arquivo contra seu checksum primeiro. `<NAME>_VERSION`, o nome do aplicativo em maiúsculas, como `HELLO_VERSION=1.1.0`, instala outro lançamento, e `<NAME>_DOWNLOAD_URL` baixa de um espelho.

## Publicar no itch.io

Defina `itch.project` com o slug `owner/game` do seu jogo no itch.io em `nsgo.yaml`. Para sobrescrever nomes de canais, defina `itch.channels` por alvo de compilação. Os padrões são `html5` para web, `osx-<arch>` para macOS, `windows-<arch>` para Windows e `linux-<arch>` para Linux.

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Com `BUTLER_API_KEY` definida como segredo no CI, compile e envie os alvos.

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

Use os mesmos `-output` e `-version` em ambos os comandos se você os sobrescrever. O upload usa o diretório de pacote de cada alvo e define a versão no itch.io para a versão da compilação. O NSGo usa `butler` no `PATH` ou baixa uma cópia fixada do itch.io. Após o primeiro upload web, defina o tipo do jogo no itch.io como HTML e marque o upload como jogável no navegador. [Documentação do Butler](https://itch.io/docs/butler/pushing.html)

## Atualizações

`updates` faz o aplicativo se manter atualizado da maneira que sua plataforma e o canal pelo qual os usuários o obtêm funcionam:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen` imprime um par de chaves e não grava nenhum arquivo: coloque a chave pública em `updates.key` e faça commit dela, e mantenha a chave secreta fora do repositório, em um gerenciador de senhas e em `NSGO_UPDATES_KEY` onde os lançamentos são compilados, como um segredo do GitHub Actions. Cada compilação direta assina os instaladores com a chave secreta e grava `appcast-<target>.xml` ao lado deles, um feed no formato do [Sparkle](https://sparkle-project.org) que o aplicativo lê em `feed`: envie os appcasts junto com os instaladores. Sem a chave secreta, `build` não grava appcast de macOS nem de Windows, pois estes instalam apenas instaladores assinados, e aplicativos Linux e Android que leem um appcast não assinado abrem a página do lançamento em vez de instalar seu pacote.

`-release-notes notes.md` coloca um arquivo Markdown com as notas do lançamento, como sua seção do changelog, dentro de cada appcast, renderizado como HTML sem o HTML bruto do próprio arquivo. Sparkle e WinSparkle o exibem em seus diálogos de atualização, e o aviso no Linux e no Android o exibe como texto abaixo da versão, com até 1.500 caracteres; os aplicativos o leem como `core.UpdateCheck.Notes`.

| Alvo | Como uma compilação direta atualiza |
| --- | --- |
| macOS | O Sparkle, que `build` coloca no aplicativo, verifica diariamente, oferece a nova versão, baixa a imagem de disco, verifica sua assinatura, a instala e reinicia o aplicativo; o menu padrão do aplicativo tem Verificar Atualizações…, que um aplicativo que define seu próprio menu adiciona com `updater.Check` |
| Windows | O WinSparkle, ao lado do executável, faz o mesmo no idioma que o aplicativo exibe ao iniciar, quando o WinSparkle o possui, e executa o instalador silenciosamente, o qual inicia a nova versão |
| Linux, Android | O aplicativo lê seu appcast e, assim que o usuário escolhe Atualizar, faz streaming e verifica o pacote assinado diretamente no disco com progresso informado (`updater.Status` e o indicador de progresso de tarefa da plataforma), depois o instala via `pkexec dpkg`, `pkexec pacman` (`.pkg.tar.gz`/`.pkg.tar.zst`), substituição atômica de AppImage (reiniciando no Linux) ou o instalador de pacotes do Android; instalações fora desses formatos ou um appcast não assinado oferecem a página do lançamento |
| iOS | O aplicativo consulta a App Store, que o atualiza, e oferece sua página lá |

Para um aplicativo web independente publicado, `updater.Check(cx)` compara o lançamento em execução com um `nsgo.json` novo e oferece recarregar após confirmação. Ele também detecta arquivos de compilação alterados sob o mesmo rótulo de versão. Não precisa de chave de appcast; canais explícitos `none`/`steam` ainda desabilitam verificações, e hosts incorporados gerenciam suas próprias recargas. Miniprogramas usam o gerenciador de atualizações de sua plataforma e reiniciam apenas quando a atualização baixada está pronta. Esses alvos verificam quando o aplicativo chama o atualizador; o momento de verificação/download em miniprogramas pertence ao host. Eles não expõem setters de preferência de verificação automática. Um manipulador `cx.CheckForUpdates` personalizado usa `UpdateCheck.Restart` para uma atualização preparada cujo rótulo de versão pode estar ausente.

### Canais

O canal decide quem atualiza o aplicativo. `-channel` substitui `updates.channel` para uma compilação, de modo que um único projeto compila para cada um:

| Canal | Para | Os pacotes |
| --- | --- | --- |
| `direct` | GitHub, um site, casks do Homebrew e winget, que instalam os próprios arquivos do lançamento | Atualizam a si mesmos como acima |
| `store` | App Store, Mac App Store, Microsoft Store, Google Play, Flathub e outras lojas | São os [pacotes de loja](stores.md) e não carregam autoatualizador; iOS e macOS consultam sua App Store sem chave, e uma instalação do Google Play pode usar o fluxo nativo de atualização do Play |
| `steam` | Steam | Produzem [diretórios de depósito](stores.md#depósitos-do-steam) que o Steam atualiza |
| `none` | Distribuições Linux e qualquer pessoa que reempacote o aplicativo | Não verificam nada |

As lojas rejeitam aplicativos que se autoatualizam, portanto envie uma compilação `store`, nunca uma direta. Cada lançamento direto com instaladores de macOS ou Windows também grava um cask do Homebrew (`dist/releases/homebrew/<name>.rb`, declarando `auto_updates true`, checksums e URLs de download para as imagens de disco compiladas e um link `binary` para cada um dos [comandos](installers.md#comandos) do aplicativo) e um manifesto multiarquivo do winget (`dist/releases/winget/<id>.yaml`, `<id>.installer.yaml` e `<id>.locale.en-US.yaml` para os instaladores NSIS compilados). Onde quer que o sistema informe quem instalou o aplicativo, o aplicativo também verifica isso: um aplicativo Android de outra loja, um Flatpak ou Snap e uma compilação do TestFlight deixam as atualizações para essa loja. Um `updater.Check` manual em uma instalação do Google Play solicita ao Play In-App Updates que ofereça seu fluxo imediato quando permitido; o Play cuida do consentimento, download, instalação e reinicialização. Compilações de desenvolvimento nunca entram nesse fluxo. Pacotes Android independentes empacotam o SDK; [hosts de incorporação](../embedding.md#android) o fornecem via Gradle.

### Verificando pelo aplicativo

`updater.Check(cx)` verifica como um item de menu *Verificar Atualizações…* faz e exibe o que encontra; `updater.CheckInBackground(cx)` exibe apenas uma versão mais nova, e `updater.CheckDaily(cx)` faz isso no máximo uma vez por dia. `updater.Status(cx)` lê o progresso ao vivo de download e instalação no Linux e Android. Enquanto `automatic` estiver ligado, o aplicativo verifica dessa forma no Linux, em compilações Android diretas e em compilações da Apple App Store ao iniciar e sempre que o usuário volta a ele; uma verificação que falha, como uma feita offline, é tentada novamente uma hora depois. Compilações de desenvolvimento nunca atualizam. Em compilações Steam, essas três funções não fazem nada.

`updater.CapabilityOf(cx)` informa como esta cópia atualiza sem fazer uma requisição de rede: `ManagedSelf`, `ManagedPage`, `ManagedDevelopment`, `ManagedChannel`, `ManagedStore` (com seu nome `Store`) ou `ManagedUnavailable`. Uma compilação de desenvolvimento, canal desabilitado ou instalação de loja produz uma explicação específica do motivo quando verificada; `core.UpdateCheck.Err` é reservado para falhas como um feed inválido ou um atualizador empacotado que não pôde ser carregado.

Leia `updater.Status(cx)` dentro de um vínculo para acompanhar `Capability`, `AutomaticChecks`, `AutomaticDownloads`, `Available`, `Notes` e `LastCheck`, e no Linux e Android a `Phase`, `Loaded` e `Total` de uma atualização (`Fraction()` para uma barra de progresso). `updater.SetAutomaticChecks(cx, on)` persiste a escolha do usuário e altera o agendador diário em tempo de execução. Sparkle e WinSparkle mantêm suas próprias preferências; Linux, Android e iOS guardam a escolha em uma partição de armazenamento privada. `updater.SetAutomaticDownloads(cx, on)` é suportado apenas no macOS, usando `updates.automatic_downloads` por padrão; outras plataformas informam falso e ignoram o setter. Compilações sem suporte e gerenciadas externamente informam ambas as configurações como falsas. O WinSparkle informa metadados de atualização encontrada lendo o appcast após seu callback de encontrado; ele ainda controla a instalação. O Linux resolve a propriedade de pacote Debian ou Arch e a identidade do AppImage na inicialização; essas cópias informam `ManagedSelf`, enquanto outras cópias não empacotadas informam `ManagedPage` antes de qualquer verificação.
