### Added

- Load older turns into a `chat.Conversation` or `chat.FloatingConversation` with `OnLoadMoreAtStart` and `LoadMoreAtStartThreshold`, keep the turn being read in place as they arrive with `core.Scroll`'s new `AnchorContent`, which both transcripts set, and stop following the end before revealing a turn with `ConversationState.StopFollowing` (#2973 by @houko).
