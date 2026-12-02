### Fixed

- Keep a scroll view following a non-animated `ScrollTo` past its end on iOS and tvOS while a layout animation shrinks it, such as a chat pinned to its last message as the software keyboard opens, instead of stopping at the end of the taller frame shown mid-animation (#2940 by @iFwu).
