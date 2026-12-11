### Added

- Expose OSC 9 and OSC 777 desktop notifications via `base/terminal.Options.OnNotification`, dispatched outside the terminal lock (#3751).
- Expose DEC mode 2048 in-band resize state via `base/terminal.Modes.InBandResize` and update local PTY winsize before emitting mode 2048 resize reports (#3752).
