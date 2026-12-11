### Fixed

- Cap `base/datatable` clipboard copies consistently by row, column, and total cell limits across multi-row, single-row, and single-column selections, decouple multi-select row clamping from column layout revisions, and store selected rows as coalesced spans to avoid redundant dense allocations on Shift-range selection (#3875).
