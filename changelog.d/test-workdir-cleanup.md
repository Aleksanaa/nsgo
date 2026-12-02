### Fixed

- Remove `go test`'s work directory after a `nsgo test -failfast` run stops on a failure, and keep tests' `t.TempDir` in it, so its paths are about 26 characters longer (#2927 by @Laotree).
