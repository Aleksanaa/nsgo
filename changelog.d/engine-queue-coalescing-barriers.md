### Changed

- Index engine message queue coalescing in O(1) with causal barrier epochs so coalesced updates never reorder ahead of callbacks, sync fences, discrete input or lifecycle messages, and add bounded per-pass batch budgets with observable queue and backpressure metrics (#3759, #3796).
