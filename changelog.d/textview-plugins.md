### Breaking

- Make formulas and diagrams `TextView` plugins: `RenderMath`, `RenderDiagram`, `IsDiagram`, `NoMathBlockScrollbar` and `NoDiagramBlockScrollbar` are gone, and display formulas and diagrams share `PartDrawing` and `PartDrawingScroll` in place of `PartMathBlockScroll`, `PartDiagramBlock` and `PartDiagramBlockScroll`, `PartMathBlock` styling only a formula's TeX. Replace `RenderMath: formula.RenderMath, RenderDiagram: diagram.RenderDiagram` with

  ```go
  Plugins: []textview.Plugin{formula.Plugin(), diagram.Plugin()}
  ```

  a custom `RenderMath` or `RenderDiagram` function with `textview.Plugin{RenderMath: f}` or `textview.Plugin{CodeLanguage: "mermaid", RenderCode: f}`, `NoMathBlockScrollbar` and `NoDiagramBlockScrollbar` with `NoDrawingScrollbar`, and in TSX `renderMath={f}` and `renderDiagram={f}` with `plugins={[{ renderMath: f }, { codeLanguage: "mermaid", renderCode: f }]}`.

### Added

- Let any package draw a code language in `TextView` with a `textview.Plugin`'s `CodeLanguage` and `RenderCode`, copied as its fenced source, shown as code while it streams in and fitted to `textview.BlockWidth`.
