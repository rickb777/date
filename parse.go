// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package date

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// MustAutoParse is as per [AutoParse] except that it panics if the string cannot be parsed.
// This is intended for setup code; don't use it for user inputs.
func MustAutoParse(value string) Date {
	d, err := AutoParse(value)
	if err != nil {
		panic(err)
	}
	return d
}

// MustAutoParseUS is as per [AutoParseUS] except that it panics if the string cannot be parsed.
// This is intended for setup code; don't use it for user inputs.
func MustAutoParseUS(value string) Date {
	d, err := AutoParseUS(value)
	if err != nil {
		panic(err)
	}
	return d
}

// AutoParse is like [ParseISO], except that it automatically adapts to a variety of date formats
// provided that they can be detected unambiguously. Specifically, this includes the widely-used
// "European" and "British" date formats but not the common US format. Surrounding whitespace is
// ignored.
//
// The supported formats are:
//
//   - all formats supported by [ParseISO]
//   - yyyy/mm/dd | yyyy.mm.dd (or any similar pattern)
//   - dd/mm/yyyy | dd.mm.yyyy (or any similar pattern)
//   - d/m/yyyy | d.m.yyyy (or any similar pattern)
//   - surrounding whitespace is ignored
func AutoParse(value string) (Date, error) {
	return autoParse(value, func(yyyy, f1, f2 string) string { return fmt.Sprintf("%s-%s-%s", yyyy, f1, f2) })
}

// AutoParseUS is like [ParseISO], except that it automatically adapts to a variety of date formats
// provided that they can be detected unambiguously. Specifically, this includes the widely-used
// "European" and "US" date formats but not the common "British" format. Surrounding whitespace is
// ignored.
//
// The supported formats are:
//
//   - all formats supported by ParseISO
//   - yyyy/mm/dd | yyyy.mm.dd (or any similar pattern)
//   - mm/dd/yyyy | mm.dd.yyyy (or any similar pattern)
//   - m/d/yyyy | m.d.yyyy (or any similar pattern)
//   - surrounding whitespace is ignored
func AutoParseUS(value string) (Date, error) {
	return autoParse(value, func(yyyy, f1, f2 string) string { return fmt.Sprintf("%s-%s-%s", yyyy, f2, f1) })
}

func autoParse(value string, compose func(yyyy, f1, f2 string) string) (Date, error) {
	abs := strings.TrimSpace(value)
	if len(abs) == 0 {
		return 0, syntaxError("date.AutoParse: cannot parse a blank string")
	}

	sign := ""
	if abs[0] == '+' || abs[0] == '-' {
		sign = abs[:1]
		abs = abs[1:]
	}

	if len(abs) >= 8 {
		i1 := -1
		i2 := -1
		var first, last rune
		// Leave punctuation in the time and offset for parseISO to validate.
		datePart, _, _ := strings.Cut(abs, "T")
		for i, r := range datePart {
			if unicode.IsPunct(r) {
				if i1 < 0 {
					i1, first = i, r
				} else {
					i2, last = i, r
				}
			}
		}

		if i1 >= 4 && i2 > i1 && first == last {
			// just normalise the punctuation
			width := utf8.RuneLen(first)
			abs = abs[:i1] + "-" + abs[i1+width:i2] + "-" + abs[i2+width:]

		} else if i1 >= 1 && i2 > i1 && first == last {
			// harder case - need to swap the field order
			f1 := abs[0:i1] // day or month
			width := utf8.RuneLen(first)
			f2 := abs[i1+width : i2] // month or day
			if len(f1) == 1 {
				f1 = "0" + f1
			}
			if len(f2) == 1 {
				f2 = "0" + f2
			}
			yyyy := abs[i2+width:]
			abs = compose(yyyy, f2, f1)
		}
	}
	return parseISO(value, sign+abs)
}

// MustParseISO is as per [ParseISO] except that it panics if the string cannot be parsed.
// This is intended for setup code; don't use it for user inputs.
func MustParseISO(value string) Date {
	d, err := ParseISO(value)
	if err != nil {
		panic(err)
	}
	return d
}

// ParseISO parses an ISO 8601 formatted string and returns the date value it represents.
// It accepts the following formats:
//
//   - the common formats ±YYYY-MM-DD and ±YYYYMMDD (e.g. 2006-01-02 and 20060102)
//   - the ordinal date representation ±YYYY-OOO (e.g. 2006-217)
//
// Parsing strictly expects within-range month, day and ordinal numbers; this behaviour is
// similar to [time.Parse]. For example, "2021-04-31" will give an error because April only
// has 30 days.
//
// # Common date formats
//
// For common formats, ParseISO will accept dates with more year digits than the four-digit
// minimum. A leading plus '+' sign is allowed and ignored. Basic format (without '-'
// separators) is allowed.
//
// If a time field is present and valid, it is ignored. For example, "2018-02-03T11:22:33Z" is
// parsed as 3rd February 2018. An error will be returned if the time is invalid, even though
// it is ignored.
//
// # Ordinal dates
//
// An ordinal date is a year with a day-of-year number. For ordinal dates, the ISO 8601
// extended format YYYY-OOO (including '-' separator) is supported, but the ISO 8601 basic
// format YYYYOOO (without '-' separator) is not supported because it could not be reliably
// distinguished from the YYYYMMDD format. See also ParseOrdinal, which accepts both formats.
//
// See also [Parse], which can be used to parse date strings in other formats; however, it
// only accepts years represented with exactly four digits.
//
// # Background
//
//   - https://en.wikipedia.org/wiki/ISO_8601#Dates
//   - https://en.wikipedia.org/wiki/ISO_8601#Ordinal_dates
//   - https://www.iso.org/obp/ui#iso:std:iso:8601:-1:ed-1:v1:en:term:3.1.3.1
func ParseISO(value string) (Date, error) {
	return parseISO(value, value)
}

// MustParseOrdinal is as per [ParseOrdinal] except that it panics if the string cannot be
// parsed. This is intended for setup code; don't use it for user inputs.
func MustParseOrdinal(value string) Date {
	d, err := ParseOrdinal(value)
	if err != nil {
		panic(err)
	}
	return d
}

// ParseOrdinal parses an ISO 8601 ordinal date representation
//
//   - basic format ±YYYYOOO (e.g. 2006217)
//   - extended format ±YYYY-OOO (e.g. 2006-217)
//
// Parsing strictly expects ordinal numbers in the range 001 to 365 (non-leap year)
// or to 366 (leap year).
//
// # Background
//
//   - https://en.wikipedia.org/wiki/ISO_8601#Ordinal_dates
func ParseOrdinal(value string) (Date, error) {
	ll := len(value)
	ord := ll - 3
	if ll > 4 && value[ord-1] != '-' {
		extended := value[:ord] + "-" + value[ord:]
		return parseISO(value, extended)
	}
	return parseISO(value, value)
}

func parseISO(input, value string) (Date, error) {
	abs := value
	sign := 1

	if len(value) > 0 {
		switch value[0] {
		case '+':
			abs = value[1:]
		case '-':
			abs = value[1:]
			sign = -1
		}
	}

	tee := strings.IndexByte(abs, 'T')
	if tee >= 8 {
		if !timeRegex1.MatchString(abs[tee:]) {
			return 0, syntaxError("date.ParseISO: date-time %q: not a time", value)
		}
		abs = abs[:tee]
	}

	dash1 := strings.IndexByte(abs, '-')
	dash2 := strings.LastIndexByte(abs, '-')

	if dash1 < 0 {
		// parse YYYYMMDD (more Y digits are allowed)
		ln := len(abs)
		fm := ln - 4
		fd := ln - 2
		if fm < 0 || fd < 0 {
			return 0, syntaxError("date.ParseISO: cannot parse %q: too short", input)
		}

		return parseYYYYMMDD(input, abs[:fm], abs[fm:fd], abs[fd:], sign)
	}

	if dash2 > dash1 {
		// parse YYYY-MM-DD (more Y digits are allowed)
		fy1 := dash1
		fm1 := dash1 + 1
		fm2 := dash2
		fd1 := dash2 + 1

		return parseYYYYMMDD(input, abs[:fy1], abs[fm1:fm2], abs[fd1:], sign)
	}

	// parse YYYY-OOO (more Y digits are allowed)
	fy1 := dash1
	fo1 := dash1 + 1

	if len(abs) != fo1+3 {
		return 0, syntaxError("date.ParseISO: cannot parse %q: incorrect length for ordinal date yyyy-ooo", input)
	}

	return parseYYYYOOO(input, abs[:fy1], abs[fo1:], sign)
}

func parseYYYYMMDD(input, yyyy, mm, dd string, sign int) (Date, error) {
	year, e1 := parseField[int](yyyy, "year", 4, -1)
	month, e2 := parseField[time.Month](mm, "month", -1, 2)
	day, e3 := parseField[int](dd, "day", -1, 2)

	err := errors.Join(e1, e2, e3)
	if err != nil {
		return 0, syntaxError("date.ParseISO: cannot parse %q: %v", input, err)
	}

	if month < time.January || month > time.December {
		return 0, outOfRangeError("month", "date.ParseISO: cannot parse %q: month %d is out of range", input, month)
	}

	t := time.Date(sign*year, month, day, 0, 0, 0, 0, time.UTC)

	// time.Date silently normalises out-of-range values (e.g. day 31 of February
	// rolls into March), which would make ParseISO accept an invalid date and
	// return the wrong day. As the month is already known to be in range, any
	// change to the day or month during construction means the day was invalid.
	if t.Day() != day || t.Month() != month {
		return 0, outOfRangeError("day", "date.ParseISO: cannot parse %q: day %d is out of range", input, day)
	}

	return encode(t), nil
}

func parseYYYYOOO(input, yyyy, ooo string, sign int) (Date, error) {
	year, e1 := parseField[int](yyyy, "year", 4, -1)
	ordinal, e2 := parseField[int](ooo, "ordinal", -1, 3)

	err := errors.Join(e1, e2)
	if err != nil {
		return 0, syntaxError("date.ParseISO: cannot parse ordinal date %q: %v", input, err)
	}

	t := time.Date(sign*year, time.January, ordinal, 0, 0, 0, 0, time.UTC)

	// A valid ordinal day (1..365, or 366 in a leap year) stays within the same
	// year. time.Date normalises anything outside that range into an adjacent
	// year, so a change of year means the ordinal day was out of range.
	if t.Year() != sign*year {
		return 0, outOfRangeError("ordinal day", "date.ParseISO: cannot parse ordinal date %q: ordinal day %d is out of range", input, ordinal)
	}

	return encode(t), nil
}

// timeRegex1 matches an ISO 8601 time in basic or extended format. Its fields must be within range;
// this includes 24:00:00 (midnight at the end of the day) and a seconds value of 60 (a leap second).
var timeRegex1 = regexp.MustCompile(`^T(?:` +
	`(?:[01][0-9]|2[0-3])(?:(?:[0-5][0-9]){0,2}|[0-5][0-9]60|:[0-5][0-9](?::(?:[0-5][0-9]|60))?)(?:[.,][0-9]+)?` +
	`|24(?:(?:00){0,2}|:00(?::00)?)(?:[.,]0+)?` +
	`)(?:Z|[+-](?:[01][0-9]|2[0-3])(?::?[0-5][0-9])?)?$`)

func parseField[T ~int](field, name string, minLength, requiredLength int) (T, error) {
	if (minLength > 0 && len(field) < minLength) || (requiredLength > 0 && len(field) != requiredLength) {
		return 0, fmt.Errorf("%s has wrong length", name)
	}
	// The sign of the year is handled by the caller, so the fields themselves
	// must contain only digits (strconv.Atoi would also accept '+' or '-').
	number, err := strconv.ParseUint(field, 10, strconv.IntSize-1)
	if err != nil {
		return 0, fmt.Errorf("invalid %s", name)
	}
	return T(number), nil
}

// MustParse is as per Parse except that it panics if the string cannot be parsed.
// This is intended for setup code; don't use it for user inputs.
func MustParse(layout, value string) Date {
	d, err := Parse(layout, value)
	if err != nil {
		panic(err)
	}
	return d
}

// Parse parses a formatted string of a known layout and returns the [Date] value it represents.
// The layout defines the format by showing how the reference date, defined
// to be
//
//	Monday, Jan 2, 2006
//
// would be interpreted if it were the value; it serves as an example of the
// input format. The same interpretation will then be made to the input string.
//
// This function actually uses [time.Parse] to parse the input and can use any
// layout accepted by [time.Parse], but returns only the date part of the
// parsed [time.Time] value.
//
// This function cannot currently parse ISO 8601 strings that use the expanded
// year format; you should use [ParseISO] to parse those strings correctly.
// That is, it only accepts years represented with exactly four digits.
func Parse(layout, value string) (Date, error) {
	t, err := time.Parse(layout, value)
	if err != nil {
		return 0, err
	}
	return encode(t), nil
}

// Error is returned by the parsing functions if the input is invalid.
type Error struct {
	Message string
	// OutOfRangeField contains the name of the field that was out of
	// range, if there was one. This is blank for most syntax errors.
	OutOfRangeField string
}

func syntaxError(msg string, args ...any) *Error {
	return &Error{
		Message: fmt.Sprintf(msg, args...),
	}
}

func outOfRangeError(field, msg string, args ...any) *Error {
	return &Error{
		Message:         fmt.Sprintf(msg, args...),
		OutOfRangeField: field,
	}
}

func (e *Error) Error() string {
	return e.Message
}
