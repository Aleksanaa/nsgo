### Changed

- Defer native view creation and pacing for `DisplayNone` subtrees until they first become visible while keeping their Go nodes, reactive graph, refs and deferred scroll/selection state intact (#3540 by @oneo-me).
