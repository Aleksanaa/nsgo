### Fixed

- Dispatch all windowed Linux Pango, Cairo and Fontconfig work onto the GTK main thread (with main-thread wait draining during resize, keydown and shutdown, direct main-thread `PangoFont` reuse, and a package mutex for windowless offscreen rendering) to eliminate random `SIGSEGV` crashes in Cairo's shared FreeType face pool.
