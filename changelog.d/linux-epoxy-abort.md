### Fixed

- Fall back from headless OpenGL on Linux hosts that have libepoxy but no libEGL or libGL, such as stock CI images, instead of aborting the process (#3659 by @houko).
