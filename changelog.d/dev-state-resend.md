### Fixed

- Resend `nsgo dev` state the dev server did not take, so a failed or refused save no longer makes the next restart restore stale `core.DevKeep`, navigation and window state, and name a `core.DevKeep` value too large to keep instead of dropping the values saved beside it (#4038).
