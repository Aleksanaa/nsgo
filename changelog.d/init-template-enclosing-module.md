### Fixed

- Make an app `nsgo init` writes from a module template into an existing module build and run with `nsgo dev`, importing its own packages by their path in that module and adding with `go get` the modules it imports that `go.mod` lacks, such as `server-todolist`'s gin and GORM, and vendoring them in a vendored module, without tidying the rest (#3231 by @houko).
- Refuse an `nsgo init` template name no NSGo Game template can have, such as one with an underscore or a leading digit, as no template before downloading anything (#3231 by @houko).
