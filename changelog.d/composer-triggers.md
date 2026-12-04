### Breaking

- `core.SuggestOptions` takes its triggers in `Triggers`, each a `core.SuggestTrigger` with the `Text`, `AllowSpaces` and `AllowedPrefixes` the options had (#3121 by @houko): replace `core.SuggestOptions{Trigger: "#", AllowSpaces: true}` with

  ```go
  core.SuggestOptions{Triggers: []core.SuggestTrigger{{Text: "#", AllowSpaces: true}}}
  ```

### Added

- Follow several triggers in one `core.Suggest`, each with its own rules, the one that opened in `Trigger`, and one `AtStart` only where it starts the text (#3121 by @houko).
- Give `chat.Composer` `Triggers` beside `Suggest`'s `@`, such as commands after `/` at the draft's start, skills after `$` and issues after `#`, each with its own rows, label and `OnAccept` (#3121 by @houko).
- Hear a `base.SuggestList`'s or `ui.SuggestList`'s accepted row with `OnAccept`, which returns the text it inserts, `""` for none, and name the list by trigger with `LabelFunc` (#2972 by @houko).
