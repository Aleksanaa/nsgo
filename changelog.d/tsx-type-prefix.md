### Breaking

- Move Mermaid diagrams out of NSGo into [NSGo Diagram](https://github.com/nsgo-dev/nsgo-diagram): `base/diagram` and `tsx/diagram` are gone, and TSX imports `Diagram` from `nsgo-diagram` rather than `nsgo/base` (#3056). Add the module with `go get github.com/nsgo-dev/nsgo-diagram`, import `diagram "github.com/nsgo-dev/nsgo-diagram"` in place of `github.com/nsgo-dev/nsgo/base/diagram` and `_ "github.com/nsgo-dev/nsgo-diagram/tsx"` in place of `github.com/nsgo-dev/nsgo/tsx/diagram`, and in TSX

  ```tsx
  import { Diagram } from "nsgo-diagram";
  ```

  A sandbox imports it once `Sandbox.Modules` lists `"nsgo-diagram"`.

### Added

- Let a package prefix its types' TSX declarations with `tsx.TypePrefix`, an option of `tsx.Register`, as `TypePrefix("Chip")` declares `chips.Size` as `ChipSize` (#3056).
