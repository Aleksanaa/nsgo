### Fixed

- Make Linux notification, portal, and input-source D-Bus worker queues non-blocking from the GTK main thread and coalesce superseded per-app launcher badge, task-progress, and input-source updates so a slow or hung desktop service cannot freeze the UI (#4023).
- Mark the `speechd` SSIP connection dead on socket read errors and automatically reconnect once before retrying `Speak` or `SpeakVoices` after `speech-dispatcher` drops an idle connection (#3980).
