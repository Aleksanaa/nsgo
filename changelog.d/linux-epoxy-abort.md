### Fixed

- Fall back from headless OpenGL on Linux hosts that have libepoxy but no libEGL or OpenGL library, such as stock CI images, instead of aborting the process, and keep OpenGL ES where only libGLESv2 is installed (#3659 by @houko).
