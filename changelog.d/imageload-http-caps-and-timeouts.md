### Fixed

- Cap `imageload.ReadAll` initial `Content-Length` preallocation and buffered response size (64 MiB), configure connect/read/resource timeouts and skip 3xx redirect bodies in `HTTPNoRedirect` across Apple, Windows, Linux and Android HTTP clients, and deduplicate concurrent restricted image fetches by canonical URL while validating every redirect hop per waiter (#3855).
