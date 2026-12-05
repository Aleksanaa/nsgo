# TSX

TSX apps, their signed packages and the sandbox live in [nsgo-dev/nsgo-tsx](https://github.com/nsgo-dev/nsgo-tsx), whose [architecture](https://github.com/nsgo-dev/nsgo-tsx/blob/main/ARCHITECTURE.md) describes them; it builds on NSGo's public API and joins the tool as a [plugin](tool.md#plugins).

A Go callback registered with `tsx.RegisterFunctions` can receive the bundle's `*core.Scope` as its first argument. `Key.Use` follows the running owner, so when the callback runs during deferred JSX rendering it sees the host tree's context, not necessarily the bundle's. To read a value provided on the bundle, [call `Key.Use` inside `Scope.Run` on the bundle's scope](../public/en/components.md#look-up-a-context-value) in the registered function itself. Wrapping the call that returns the node does not switch owners when the node renders later.
