### Fixed

- Serve automation app tools and resources deterministically across every live graph in a process, omitting and rejecting names or URIs registered by multiple graphs (#3996).
- Share a single process-wide `/_nsgo/events` listener across remounts of the wrapped main view and `WrapApp` so remounting does not leak SSE connections or duplicate handoffs (#3997).
- Key `nsgo dev` window snapshots and `base.NewNav` state by graph identity and recycled live slots so reopened windows, remounted navs, and multi-engine processes restore the right state without accumulating dead keys (#3998).
- Remove the temporary `nsgo-test-*` directory created by `engine.Options.UseTest` and the HarmonyOS test host once the test engine shuts down (#3958).
