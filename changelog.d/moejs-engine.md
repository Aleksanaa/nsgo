### Breaking

- Remove `tsx.Limits.Stack` and the `stack` key of `-limits`, as TSX's native engine bounds every call at 4,096 frames: delete the field and the key; a recursion past that depth still throws a catchable `RangeError`.

### Changed

- Run TSX apps on moejs instead of goja, which runs their JavaScript two to seven times as fast with far fewer allocations, and makes `tsx.Limits.Memory` bound what a sandboxed package keeps, objects and closures included; a built-in that knows its size, such as `new ArrayBuffer`, throws a catchable `RangeError` past the budget, and a budget cut drops the promise reactions queued in its slice.
