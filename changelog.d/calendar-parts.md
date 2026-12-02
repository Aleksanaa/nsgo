### Added

- `base.Calendar` takes parts the app places with `Parts` (`CalendarControl`, `CalendarHeading`, `CalendarGrid`, `CalendarHeaderCell` and `CalendarCell`, whose day states reach `Cell` and data styles), multiple dates, `Deselectable`, `ReadOnly`, a controlled `Month`, change reasons (`OnValueChange`, `OnMonthChange`), `Min` and `Max`, unavailable days apart from disabled ones, ranges bounded by `MinDays` and `MaxDays` that span no unavailable day unless `AllowUnavailable`, a preview of a half range that Escape drops, `PageBy`, `FitWeeks`, `HideOutsideDays`, `Today` and `TimeZone` (#2994 by @oneo-me).

### Changed

- A calendar names its weekdays, months and days in the user's language, says the months it turns to, puts its Tab stop on the first day that can be picked when no day is selected and today is not shown, and swaps a range's ends when its end is picked before its start (#2994 by @oneo-me).
