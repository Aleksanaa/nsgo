### Fixed

- Serialize platform `cloud` mutations (`Set`, `Delete`, `WriteFile`, `DeleteFile`) in call order so back-to-back writes to the same key or file cannot land out of order (#4021).
- Serialize Android `cloud` key-value snapshot operations in a single-open read-modify-write queue and stop treating failed opens or conflicts as an empty store (#3999).
- Report Android `cloud.DeleteFile` and `cloud.ReadFile` Play Games failures accurately, always close opened snapshots with `discardAndClose`, and bound runtime reply waits with timeout and disconnect handling (#4000).
