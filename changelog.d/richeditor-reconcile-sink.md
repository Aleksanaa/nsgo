### Changed

- Eliminate O(N^2) block reconciliation, full-document text rebuilds, and whole-document hidden input sink serialization on every edit in `base/richeditor` by indexing old sibling blocks, pruning unchanged subtrees with indexed decorations, and scoping the native input sink to a local window around the active textblock (#3848).
