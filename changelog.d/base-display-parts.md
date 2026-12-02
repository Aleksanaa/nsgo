### Added

- Let apps place the parts of `base.Progress`, `Avatar`, `Pagination` and `Scrollbar` with `Parts` (`ProgressTrack`, `ProgressIndicator`, `AvatarImage`, `AvatarFallback`, `PaginationControl`, `ScrollbarThumb`), and add `Progress.Min` and `Max`, `Avatar.LabelFunc` and `KeepPrevious`, `Pagination.FirstLast`, `Boundaries` and `base.PaginationItems`, and `Scrollbar.AreaHovered`, `ForceMount` and its data states (#2960 by @oneo-me).
- Export a `base.Carousel`'s slide state as `CarouselState`, which its controls take outside it, and add `SlidesPerPage`, `Align`, `DragFree`, `SkipSnaps` and `Autoplay` (#2960 by @oneo-me).
- Take a `base.ResizablePanelGroup`'s panels as `ResizablePanel` and `ResizableHandle` children, sized in percent, collapsible and saved with `AutoSave`, with handles that take room (`TakesRoom`) (#2960 by @oneo-me).
- Give `base/toast`'s `Toast` a `Ref`, `base.Hooks`, `SwipeDirections`, `SwipeValues` and `NoAnnounce`, and `Manager` `Pause` for one toast (#2960 by @oneo-me).
- Take `PartStates` on `core.Text`, `core.Image` and `core.Scroll` (#2960 by @oneo-me).
