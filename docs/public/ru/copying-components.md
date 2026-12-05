---
title: Копирование компонентов
description: Копируйте компоненты вроде chat и file-picker в приложение через nsgo add и держите их в актуальном состоянии.
group: Компоненты
order: 53
---

Когда компонент нужно изменить, а не настроить, скопируйте его в приложение. Копия становится вашим собственным кодом на Go.

## Скопировать компонент

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

Копируемые компоненты NSGo: `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor` и `terminal`. Любой модуль может объявить свои в `nsgo-module.yaml`; копируйте их через `nsgo add <module>#<component>`.

Копии попадают в `components/<package>` рядом с `nsgo.yaml`. Папку можно изменить в `nsgo.yaml`:

```yaml
components:
  dir: ui/components
```

`nsgo add` показывает план перед записью. Он проверяет загрузку, отклоняет рискованный код, переписывает импорты на путь копии, генерирует её переводы и добавляет в `go.mod` то, что ей нужно.

## Посмотреть свои изменения

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

В каждой копии есть `nsgo-copy.yaml` с записью, откуда она взята; с ним сравнивает `nsgo diff`.

## Обновить копию

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` сохраняет ваши правки: файлы, которые менял только автор, обновляются, а те, что меняли только вы, остаются. Если файл меняли оба, он останавливается без записи; перенесите правки вручную:

1. `nsgo diff chat > chat.patch` сохраняет ваши правки.
2. Отмените свои правки в конфликтном файле.
3. `nsgo add chat@v0.5.0` берёт новую версию.
4. Снова примените `chat.patch`, затем запустите `nsgo diff chat` и `nsgo check`.

## Когда NSGo меняется

Копия может перестать компилироваться после изменения API NSGo. `nsgo add` предупреждает перед обновлением, которое сломает копию. `nsgo check` предупреждает, когда версия копии отличается от требуемой в `go.mod`, и называет копию, если она не собирается, с командами для обновления.

## Лицензии

Файлы лицензий переезжают вместе с копией, а `nsgo build` указывает копию в `THIRD_PARTY_NOTICES.txt`. Для компонентов под Apache-2.0, таких как `chat`, помечайте изменённые файлы; `nsgo diff -stat` их перечисляет.
