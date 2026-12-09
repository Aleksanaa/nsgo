### Fixed

- Scroll large `base/datatable.DataTable` views 1:1 in content points over a sliding window instead of scaling scroll input past 3 000 000 points, matching ordinary `Scroll` and `List` mouse-wheel, trackpad and touch feel while mapping the scroll bar over the full range via `Scroll.VirtualRange`, and forward wheel scrolling over the table header to the body.
