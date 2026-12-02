package cldr

import "strings"

// Regional is how a locale's region reads weeks, times and measures,
// as CLDR 48's supplemental data has it, Intl's names for its values:
// FirstDayOfWeek 1 for Monday to 7 for Sunday (ISO 8601), HourCycle
// "h11", "h12", "h23" or "h24", MeasurementSystem "metric", "us" or
// "uk", TemperatureUnit "celsius" or "fahrenheit".
type Regional struct {
	FirstDayOfWeek    int
	HourCycle         string
	MeasurementSystem string
	TemperatureUnit   string
}

// RegionalOf is locale's regional preferences: what its Unicode extension
// sets (-u-fw-, -u-hc-, -u-ms-, -u-mu-), else its region's, likely or
// given, else its language's hours.
func RegionalOf(locale string) Regional {
	t, _ := ParseTag(locale)
	region := t.CanonicalRegion()
	r := Regional{FirstDayOfWeek: firstDayOf(region), HourCycle: cycleOf(hourLetter(dataAt(find(locale)))),
		MeasurementSystem: measurementOf(region), TemperatureUnit: temperatureOf(region)}
	if fw := weekdays[t.TypeForKey("fw")]; fw > 0 {
		r.FirstDayOfWeek = fw
	}
	if hc := t.TypeForKey("hc"); hc == "h11" || hc == "h12" || hc == "h23" || hc == "h24" {
		r.HourCycle = hc
	}
	switch t.TypeForKey("ms") {
	case "metric":
		r.MeasurementSystem = "metric"
	case "ussystem":
		r.MeasurementSystem = "us"
	case "uksystem":
		r.MeasurementSystem = "uk"
	}
	switch t.TypeForKey("mu") {
	case "celsius":
		r.TemperatureUnit = "celsius"
	case "fahrenhe":
		r.TemperatureUnit = "fahrenheit"
	}
	return r
}

// weekdays are the -u-fw- values' ISO 8601 numbers.
var weekdays = map[string]int{"mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6, "sun": 7}

// firstDayOf is CLDR's weekData firstDay of region, Monday where it
// names none.
func firstDayOf(region string) int {
	if len(region) != 2 {
		return 1
	}
	for i := 0; i+3 < len(firstDays); i += 4 {
		if firstDays[i:i+2] == region {
			return int(firstDays[i+2] - '0')
		}
	}
	return 1
}

// measurementOf is CLDR's measurementData of region.
func measurementOf(region string) string {
	switch region {
	case "US", "LR", "MM", "PR", "AS", "GU", "MP", "VI", "UM":
		return "us"
	case "GB":
		return "uk"
	}
	return "metric"
}

// temperatureOf is CLDR's temperature unit preference of region.
func temperatureOf(region string) string {
	switch region {
	case "US", "BS", "BZ", "KY", "PW", "PR", "AS", "GU", "MP", "VI", "UM":
		return "fahrenheit"
	}
	return "celsius"
}

// cycleOf is the hour cycle of an hour letter.
func cycleOf(letter byte) string {
	switch letter {
	case 'h':
		return "h12"
	case 'K':
		return "h11"
	case 'k':
		return "h24"
	}
	return "h23"
}

// hourOf is the hour letter of a -u-hc- value in locale, 0 for none.
func hourOf(locale string) byte {
	_, ext, ok := strings.Cut(strings.ToLower(locale), "-u-")
	if !ok {
		return 0
	}
	keys := strings.Split(ext, "-")
	for i, k := range keys {
		if k == "hc" && i+1 < len(keys) {
			switch keys[i+1] {
			case "h11":
				return 'K'
			case "h12":
				return 'h'
			case "h23":
				return 'H'
			case "h24":
				return 'k'
			}
		}
	}
	return 0
}
