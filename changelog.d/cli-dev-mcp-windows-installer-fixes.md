### Fixed

- Skip the single-instance lock for Linux and Windows `nsgo dev` builds so overlapping hot reloads and dev runs alongside installed copies do not hand off and exit (#3991).
- Reserve `shader` and `sign` in `nsgo`'s built-in command list so same-named extensions are not shown in usage or matched by extension lookup (#3992).
- Record installed files and directories in the Windows installer so upgrades remove dropped entries, failed extractions restore replaced files, and uninstall removes empty install folders (#3993).
- Restart the `nsgo dev -automation` child process started by `nsgo mcp` after the app exits instead of failing every subsequent tool call (#3994).
- Stage `nsgo dev -target tui` rebuilds in fresh directories so a failed rebuild leaves the running app's executable, resources and native libraries intact (#3995).
