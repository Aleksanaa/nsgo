### Changed

- Draw and present (`Present1`) only changed regions in Windows transparent windows and panels without extra composition layers, and skip flat filtered views (such as `DropShadow`) outside partial frame damage areas (#3783 by @oneo-me).
