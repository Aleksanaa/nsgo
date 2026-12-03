### Fixed

- Stop `core` importing `net` on Windows through the crash report lock's `golang.org/x/sys/windows` import, so an offline app links networking only through its backend or its own code (#2989 by @houko).
