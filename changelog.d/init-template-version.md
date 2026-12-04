### Fixed

- Require NSGo at the version `nsgo init -template <name>@<version>` names for one of its own templates, rather than the running nsgo's, which may not read the `nsgo.yaml` the template writes, and keep that `nsgo.yaml`'s plugins as tools when the running nsgo lacks some of its fields (#3213 by @houko).
