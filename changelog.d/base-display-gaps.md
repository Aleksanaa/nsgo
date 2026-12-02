### Added

- Let a `base.ProgressIndicator`'s fill win over the app's length while determinate with `FillWins` (#2987 by @oneo-me).
- Let a `base.AvatarImage` take a source of its own, `Src` or `SrcFunc`, pixels, drawings and data included, and its image's loading handlers (#2987 by @oneo-me).
- Add `base.PaginationRange`, which picks the pages by how many show on each side of the current one (#2987 by @oneo-me).
- Let a `base.Carousel` ask the app before each move with its reason (`OnChanging`, `CarouselReason`), page by the slides that fit (`FitPages`) and take its autoplay from the app (`Playing`, `OnPlayingChange`), and add `CarouselState.Offset`, `Progress`, `Playing` and `SetPlaying` (#2987 by @oneo-me).
- Let a `base.Scrollbar` page toward a press on its track with `PageOnTrackPress`, and end a drag of its thumb where it started on Escape (#2987 by @oneo-me).
- Let a `base.ResizablePanelGroup` ask the app before every change of its layout with its reason (`OnResizing`, `ResizeChange`, `ResizeReason`), move its handles with the keyboard (`Keyboard`, `Step`, `LargeStep`), and put a drag's layout back on Escape (#2987 by @oneo-me).
- Let `base/toast`'s `Toast` take its swipe on its root with no view around it (`SwipeOnRoot`), report a swipe starting and ending (`OnSwipeStart`, `OnSwipeEnd`) and take its swipe directions from state (`SwipeDirectionsFunc`) (#2987 by @oneo-me).
