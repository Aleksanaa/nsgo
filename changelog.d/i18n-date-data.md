### Added

- `i18n.RegionalOf`, `DatePattern`, `FormatDateToParts`, `MonthNames`, `WeekdayNames` and `DayPeriods` read a locale's first day of the week, date patterns, typed date parts and names of months, weekdays and day periods by its string (#2959 by @oneo-me).

### Fixed

- Start weeks in China and the United Arab Emirates on Monday and in Iceland on Sunday, by CLDR 48's weekData, which now generates the first days and likely regions (#2959 by @oneo-me).
