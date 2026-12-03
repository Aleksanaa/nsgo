package base

import (
	"strings"
	"time"
	"unicode"

	"github.com/nsgo-dev/nsgo/i18n"
)

// dateToken is a run of digits or of letters in typed text.
type dateToken struct {
	word string
	num  int
	// digits is how many digits a number has, 0 for a word.
	digits int
	// colon says a ':' follows it.
	colon bool
}

// asciiDigit is r as an ASCII digit, from any script's decimal digits.
func asciiDigit(r rune) (rune, bool) {
	if r >= '0' && r <= '9' {
		return r, true
	}
	if !unicode.IsDigit(r) {
		return 0, false
	}
	// Decimal digits come in blocks of ten from their zero.
	zero := r
	for unicode.IsDigit(zero-1) && r-zero < 9 {
		zero--
	}
	return '0' + (r-zero)%10, true
}

// dateTokens splits text into its numbers and words.
func dateTokens(text string) []dateToken {
	var out []dateToken
	// in is 1 in a number, 2 in a word.
	in := 0
	var word []rune
	end := func() {
		if in == 2 {
			out = append(out, dateToken{word: strings.ToLower(string(word))})
		}
		in, word = 0, nil
	}
	for _, r := range text {
		if d, ok := asciiDigit(r); ok {
			if in != 1 {
				end()
				in = 1
				out = append(out, dateToken{})
			}
			t := &out[len(out)-1]
			if t.digits < 9 {
				t.num = t.num*10 + int(d-'0')
			}
			t.digits++
			continue
		}
		if unicode.IsLetter(r) {
			if in != 2 {
				end()
				in = 2
			}
			word = append(word, r)
			continue
		}
		end()
		if n := len(out); r == ':' && n > 0 && out[n-1].digits > 0 {
			out[n-1].colon = true
		}
	}
	end()
	return out
}

// datePeriod reads word as AM or PM: English's a, am, p, pm, or locale's
// names.
func datePeriod(locale, word string) (pm, ok bool) {
	switch strings.TrimRight(word, ".") {
	case "a", "am":
		return false, true
	case "p", "pm":
		return true, true
	}
	for _, w := range []i18n.NameWidth{i18n.AbbreviatedName, i18n.WideName, i18n.NarrowName} {
		for _, p := range i18n.DayPeriods(locale, w) {
			if strings.ToLower(p.Name) == word {
				switch p.Type {
				case "am":
					return false, true
				case "pm":
					return true, true
				}
			}
		}
	}
	return false, false
}

// dateMonth reads word as a month's name in locale or English, or the
// start of one, three letters at least.
func dateMonth(locale, word string) (int, bool) {
	for _, lang := range []string{locale, "en"} {
		for _, w := range []i18n.NameWidth{i18n.WideName, i18n.AbbreviatedName} {
			for _, c := range []i18n.NameContext{i18n.FormatContext, i18n.StandAloneContext} {
				for m, name := range i18n.MonthNames(lang, w, c) {
					name = strings.ToLower(strings.TrimRight(name, "."))
					if name == word || len([]rune(word)) >= 3 && strings.HasPrefix(name, word) {
						return m + 1, true
					}
				}
			}
		}
	}
	return 0, false
}

// dateOrder is the order locale writes a numeric date's year, month and
// day in, as 'y', 'M' and 'd'.
func dateOrder(locale string) string {
	order := ""
	for _, r := range i18n.DatePattern(locale, i18n.DateOptions{Skeleton: "yMd"}) {
		switch r {
		case 'L':
			r = 'M'
		case 'y', 'M', 'd':
		default:
			continue
		}
		if !strings.ContainsRune(order, r) {
			order += string(r)
		}
	}
	if len(order) != 3 {
		return "yMd"
	}
	return order
}

// fullYear is a two-digit year y as the year of the century that puts it
// within 50 years of today's.
func fullYear(y int, today time.Time) int {
	full := today.Year()/100*100 + y
	switch {
	case full > today.Year()+50:
		full -= 100
	case full <= today.Year()-50:
		full += 100
	}
	return full
}

// parseDateText reads a date, a time, or both, typed or pasted in
// locale's way: ISO's 2026-11-25 and 13:04:05, the locale's digits in its
// order (11/25/2026, 25.11.26), month names (Nov 25, 2026; 25 novembre
// 2026), two-digit years within 50 years of today, and AM and PM. It
// reads the date only with date, the time only with clock, and both with
// both: a missing year is today's, a date without a time is at midnight,
// and a time without a date is on today.
func parseDateText(locale, text string, date, clock bool, today time.Time) (time.Time, bool) {
	tokens := dateTokens(strings.TrimSpace(text))
	if len(tokens) == 0 {
		return time.Time{}, false
	}
	var t TimeOfDay
	period := -1
	var nums []dateToken
	month := 0
	for i := 0; i < len(tokens); i++ {
		tk := tokens[i]
		switch {
		case tk.digits > 0 && tk.colon && clock:
			// A time: the hour, then the minute and the second.
			t.Hour = tk.num
			if i+1 < len(tokens) && tokens[i+1].digits > 0 {
				i++
				t.Minute = tokens[i].num
				if tokens[i].colon && i+1 < len(tokens) && tokens[i+1].digits > 0 {
					i++
					t.Second = tokens[i].num
				}
			}
			period = max(period, 0)
		case tk.digits > 0:
			nums = append(nums, tk)
		case tk.word == "t" && date && clock:
		default:
			if pm, ok := datePeriod(locale, tk.word); ok && clock {
				if pm {
					period = 2
				} else {
					period = 1
				}
				continue
			}
			if m, ok := dateMonth(locale, tk.word); ok && date && month == 0 {
				month = m
				continue
			}
			// Words between fields, as "de" and "年", pass; others do not.
			if len([]rune(tk.word)) > 2 {
				return time.Time{}, false
			}
		}
	}
	if clock && !date && period >= 0 && len(nums) == 1 && nums[0].digits <= 2 {
		// "9 pm": an hour alone.
		t.Hour, nums = nums[0].num, nil
	}
	switch period {
	case 1, 2:
		if t.Hour < 1 || t.Hour > 12 {
			return time.Time{}, false
		}
		t.Hour %= 12
		if period == 2 {
			t.Hour += 12
		}
	}
	if t.Hour > 23 || t.Minute > 59 || t.Second > 59 {
		return time.Time{}, false
	}
	if !date {
		if len(nums) > 0 || period < 0 {
			return time.Time{}, false
		}
		return t.on(midnight(today)), true
	}
	y, m, d := today.Year(), month, 0
	switch {
	case month > 0 && len(nums) == 1:
		d = nums[0].num
	case month > 0 && len(nums) == 2:
		day, year := nums[0], nums[1]
		if day.digits > 2 || strings.Index(dateOrder(locale), "y") < strings.Index(dateOrder(locale), "d") && year.digits <= 2 {
			day, year = year, day
		}
		d, y = day.num, year.num
		if year.digits <= 2 {
			y = fullYear(y, today)
		}
	case month == 0 && len(nums) == 3:
		order := dateOrder(locale)
		if nums[0].digits > 2 {
			order = "yMd"
		}
		for i, field := range order {
			n := nums[i]
			switch field {
			case 'y':
				y = n.num
				if n.digits <= 2 {
					y = fullYear(y, today)
				}
			case 'M':
				m = n.num
			case 'd':
				d = n.num
			}
		}
	default:
		return time.Time{}, false
	}
	if y < 1 || y > 9999 || m < 1 || m > 12 || d < 1 || d > daysIn(y, time.Month(m)) {
		return time.Time{}, false
	}
	if clock && period < 0 {
		t = TimeOfDay{}
	}
	return NewDate(y, time.Month(m), d, t), true
}

// daysIn is how many days month m of year y has.
func daysIn(y int, m time.Month) int { return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day() }
