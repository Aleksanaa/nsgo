### Fixed

- Connect `nsgo test -target web` and `nsgo dev -target web -automation` headless browsers over `--remote-debugging-pipe` instead of an unauthenticated loopback TCP debugging port (#4031).
- Handle `SIGHUP` and `SIGQUIT` in `nsgo` and guard `dev.services` and `nsgo test` process groups with the owner-death watchdog so child processes stop even on terminal hangup or crash (#4027).
- Stage full macOS `nsgo dev` `.app` rebuilds into a sibling directory so failed rebuilds leave the running bundle intact and retired bundles are cleaned up only after handoff (#4049).
