### Fixed

- Serialize `widget.Update` timeline writes per kind so concurrent updates cannot prune each other's images (#4001).
- Prune stale images from running iOS Live Activities on update and remove the directory on immediate dismissal (#4002).
- Ensure watchOS alerts without actions or queued behind another alert always run their callbacks once (#3982).
- Clip watchOS text input past `MaxLength` on a UTF-16 character boundary and sync the clipped text back to the host field (#3983).
