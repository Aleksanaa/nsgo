### Fixed

- Videos on Linux report `OnError` with a `*core.MediaError` whose `Reason` is `core.MediaErrorNoPlayer` instead of aborting the app when GStreamer has no `playbin3` element.
