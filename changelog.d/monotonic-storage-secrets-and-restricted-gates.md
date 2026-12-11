### Security

- Enforce monotonic nesting and quota narrowing in `Scope.ProvideStorage` and `Scope.ProvideSecrets`, reject NUL bytes in storage keys, escape Windows Credential Manager target separators, and refuse `Store`, `CloudStore`, `OpenFile`, `RevealFile`, `TrashFile`, `Share`, `InstallPackage`, `SetLaunchAtLogin`, `RegisterHotKey`, and `NewTray` in restricted scopes (#3843).
