---
title: Внесение изменения
description: "Что нужно pull request в NSGo: все бэкенды, тесты, документация и строка в changelog."
group: Участие в разработке
order: 112
---

## Перед началом

Для всего, что крупнее исправления, откройте issue или обсуждение, чтобы сначала договориться о дизайне. Открытые вопросы решаются в [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions).

## Все бэкенды

Изменение в одном бэкенде обычно нужно и в других. Сделайте его на всех целях или запишите пробел в [дорожную карту](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).

## Проверки

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

Добавьте тест на то, что меняете, и запустите [галерею](../contributing.md#галерея) на затронутых платформах. Форматируйте через `gofmt`; CI падает на неотформатированных файлах.

## Pull request

1. Назовите его как Conventional Commit, например `fix(linux): keep the caret after a paste`; это название станет squash-коммитом.
2. Заполните шаблон: затронутые цели, снимки до и после, запущенные проверки.
3. Заполните блок `Local CI`: отправленный коммит, его базу на `main`, каждую команду с кодом выхода в виде `→ N`, результат и то, что не покрывает локальный запуск.

Бот ставит pull request метку `local-ci-pass`, `local-ci-fail` или `local-ci-skipped` по этому блоку. Слияние всё равно решают обязательные проверки.

## Документация и changelog

- Обновляйте документ, факты которого меняются: `docs/architecture/` — как устроен NSGo, `docs/public/` — как его используют приложения ([Документация и сайт](docs.md)).
- Держите `README.md` и `docs/readme/README.zh-CN.md` равнозначными.
- Записывайте видимое пользователям одной строкой, например `(#12 by @you)`, в отдельном файле в `changelog.d/` под своим заголовком, например `### Fixed` ([формат](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)).
- Изменения, вынуждающие приложения править код, кладите под `### Breaking` с описанием, как обновиться.
