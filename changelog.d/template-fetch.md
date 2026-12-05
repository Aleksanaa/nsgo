### Added

- Add the `fetch` module template, which `nsgo init -template fetch` writes: a search of GitHub's repositories through its public JSON API over `net/http`, with a spinner, the results, a line when none match and the error with a retry, GitHub's rate limit included, and tests that swap the HTTP client's transport for canned answers so they never touch the network (#3234 by @houko).
