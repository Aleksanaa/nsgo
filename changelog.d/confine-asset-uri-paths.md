### Security

- Confine `asset:` URI reads in `imageload`, `videoalpha`, `core.Access`, and platform media resolvers with `os.OpenRoot` and strict relative-path validation to prevent path traversal and symlink escapes outside the resource root (#3854).
