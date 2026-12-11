### Fixed

- Serialize Apple `AudioQueue` stop/dispose against resume, synchronize `microphone.RecordWAV` startup session handoff, unblock Linux `Stop` on stalled PulseAudio/ALSA sources, and end Windows `PauseOnInterruption` recordings with `ErrInterrupted` on permanent endpoint invalidation (#3861).
