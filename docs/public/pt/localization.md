---
title: Localização
description: Traduza as mensagens de um app e siga o idioma que ele mostra.
group: Conceitos principais
order: 33
---

## Mensagens

Coloque um arquivo YAML por idioma em `locales/` ao lado do `nsgo.yaml`, em ICU MessageFormat:

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`, `build` e `test` transformam cada mensagem em uma função Go, como `locales.Greeting(cx, "Ada")`, que segue o idioma do app quando ele muda. `nsgo i18n` faz só essa etapa.

- As mensagens formatam plurais, números e datas: `{d, date, medium}`.
- Uma `description` ajuda os tradutores.
- `appName` nomeia o app em cada idioma; uma chave como `NSCameraUsageDescription` traduz esse texto de permissão ([permissões](permissions.md#descrições-de-uso)).

## O idioma

`cx.SetLocale("de")` escolhe um idioma, e idiomas da direita para a esquerda espelham o layout. `cx.SetLocale("")` volta a seguir o sistema.

Para achar texto não traduzido ou cortado, execute uma pseudolocalidade:

```sh
nsgo dev -lang en-XA
```

Qualquer build também aceita `--nsgo-lang=en-XA`.

## Semanas, horas e medidas

`i18n.Regional(cx)` dá o primeiro dia da semana do usuário, o relógio de 12 ou 24 horas e as unidades. Seletores de data e campos de hora o seguem. `i18n.RegionalOf(lang)` dá os padrões de um idioma, com nomes de meses e dias da semana para montar calendários.

## As palavras do NSGo

Os componentes do NSGo já vêm traduzidos. Para outro idioma, adicione uma chave com o nome do pacote, como `github.com/nsgo-dev/nsgo/base/locales`, com suas mensagens no seu arquivo. O `nsgo` avisa quando falta a uma dependência um dos seus idiomas; `i18n: { coverage: off }` no `nsgo.yaml` desativa isso.
