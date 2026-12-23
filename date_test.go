// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package date

import (
	"fmt"
	"runtime/debug"
	"testing"
	"time"

	"github.com/rickb777/date/v2/clock"
	"github.com/rickb777/period"
)

func same(d Date, t time.Time) bool {
	yd, wd := d.ISOWeek()
	yt, wt := t.ISOWeek()
	return d.Year() == t.Year() &&
		d.Month() == t.Month() &&
		d.Day() == t.Day() &&
		d.Weekday() == t.Weekday() &&
		d.YearDay() == t.YearDay() &&
		yd == yt && wd == wt
}

func TestDate_New(t *testing.T) {
	cases := []string{
		"0000-01-01T00:00:00+00:00",
		"0001-01-01T00:00:00+00:00",
		"1614-01-01T01:02:03+04:00",
		"1970-01-01T00:00:00+00:00",
		"1815-12-10T05:06:07+00:00",
		"1900-01-01T00:00:00+00:00",
		"1901-09-10T00:00:00-05:00",
		"1998-09-01T00:00:00-08:00",
		"2000-01-01T00:00:00+00:00",
		"9999-12-31T00:00:00+00:00",
	}
	for i, c := range cases {
		tIn, err := time.Parse(time.RFC3339, c)
		if err != nil {
			t.Errorf("%d: New(%v) cannot parse input: %v", i, c, err)
			continue
		}
		dOut := New(tIn.Year(), tIn.Month(), tIn.Day())
		if !same(dOut, tIn) {
			t.Errorf("%d: New(%v) == %v, want date of %v", i, c, dOut, tIn)
		}
		dOut = NewAt(tIn)
		if !same(dOut, tIn) {
			t.Errorf("%d: NewAt(%v) == %v, want date of %v", i, c, dOut, tIn)
		}
	}
}

func TestDate_Today(t *testing.T) {
	today := Today()
	now := time.Now()
	if !same(today, now) {
		t.Errorf("Today == %v, want date of %v", today, now)
	}
	today = TodayUTC()
	now = time.Now().UTC()
	if !same(today, now) {
		t.Errorf("TodayUTC == %v, want date of %v", today, now)
	}
	cases := []int{-10, -5, -3, 0, 1, 4, 8, 12}
	for _, c := range cases {
		location := time.FixedZone("zone", c*60*60)
		today = TodayIn(location)
		now = time.Now().In(location)
		if !same(today, now) {
			t.Errorf("TodayIn(%v) == %v, want date of %v", c, today, now)
		}
	}
}

func TestDate_Time(t *testing.T) {
	cases := []struct {
		d Date
	}{
		{d: New(-1234, time.February, 5)},
		{d: New(-1, time.January, 1)},
		{d: New(0, time.April, 12)},
		{d: New(1, time.January, 1)},
		{d: New(1946, time.February, 4)},
		{d: New(1970, time.January, 1)},
		{d: New(1976, time.April, 1)},
		{d: New(1999, time.December, 1)},
		{d: New(1111111, time.June, 21)},
	}
	zones := []int{-12, -10, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 8, 12}
	for i, c := range cases {
		t.Run(fmt.Sprintf("%d %s", i, c.d), func(t *testing.T) {
			d := c.d
			tUTC := d.MidnightUTC()
			if !same(d, tUTC) {
				t.Errorf("%d: %v.MidnightUTC() == %v, want date part %v", i, d, tUTC, d)
			}
			if tUTC.Location() != time.UTC {
				t.Errorf("%d: %v.MidnightUTC() == %v, want %v", i, d, tUTC.Location(), time.UTC)
			}

			tLocal := d.Midnight()
			if !same(d, tLocal) {
				t.Errorf("%d: %v.Midnight() == %v, want date part %v", i, d, tLocal, d)
			}
			if tLocal.Location() != time.Local {
				t.Errorf("%d: %v.Midnight() == %v, want %v", i, d, tLocal.Location(), time.Local)
			}

			for _, z := range zones {
				location := time.FixedZone("zone", z*60*60)
				tInLoc := d.MidnightIn(location)
				if !same(d, tInLoc) {
					t.Errorf("%d: %v.MidnightIn(%d) == %v, want date part %v", i, d, z, tInLoc, d)
				}
				h, m, s := tInLoc.Clock()
				if s != 0 {
					t.Errorf("%d: %v.MidnightIn(%d) == %v, want zero seconds but got %d", i, d, z, tInLoc.Location(), s)
				}
				if m != 0 {
					t.Errorf("%d: %v.MidnightIn(%d) == %v, want zero minutes but got %d", i, d, z, tInLoc.Location(), m)
				}
				if h != 0 {
					t.Errorf("%d: %v.MidnightIn(%d) == %v, want zero hours but got %d", i, d, z, tInLoc.Location(), h)
				}
				if tInLoc.Location() != location {
					t.Errorf("%d: MidnightIn(%v) == %v, want %v", i, d, tInLoc.Location(), z)
				}

				t2 := d.Time(clock.New(1, 2, 3, 0), location)
				if !same(d, t2) {
					t.Errorf("%d: %v.MidnightIn(%d) == %v, want date part %v", i, d, z, t2, d)
				}
				h, m, s = t2.Clock()
				if s != 3 {
					t.Errorf("%d: %v.MidnightIn(%d) == %v, want three seconds but got %d", i, d, z, t2.Location(), s)
				}
				if m != 2 {
					t.Errorf("%d: %v.MidnightIn(%d) == %v, want two minutes but got %d", i, d, z, t2.Location(), m)
				}
				if h != 1 {
					t.Errorf("%d: %v.MidnightIn(%d) == %v, want one hour but got %d", i, d, z, t2.Location(), h)
				}
				if t2.Location() != location {
					t.Errorf("%d: MidnightIn(%v) == %v, want %v", i, d, t2.Location(), z)
				}
			}
		})
	}
}

func TestDate_Time_daylightSaving(t *testing.T) {
	cases := []struct {
		zone string
		d    Date
		c    clock.Clock
		exp  string
	}{
		// clocks go forward at 01:00 UTC
		{zone: "Europe/London", d: New(2015, time.March, 29), c: 0, exp: "2015-03-29T00:00:00Z"},
		{zone: "Europe/London", d: New(2015, time.March, 29), c: clock.New(0, 30, 0, 0), exp: "2015-03-29T00:30:00Z"},
		{zone: "Europe/London", d: New(2015, time.March, 29), c: clock.New(1, 30, 0, 0), exp: "2015-03-29T02:30:00+01:00"}, // skipped
		{zone: "Europe/London", d: New(2015, time.March, 29), c: clock.New(12, 1, 2, 3), exp: "2015-03-29T12:01:02.003+01:00"},
		{zone: "Europe/London", d: New(2015, time.March, 29), c: clock.Day, exp: "2015-03-30T00:00:00+01:00"},
		{zone: "Europe/London", d: New(2015, time.March, 30), c: -clock.Hour, exp: "2015-03-29T23:00:00+01:00"},
		// clocks go back at 01:00 UTC
		{zone: "Europe/London", d: New(2015, time.October, 25), c: 0, exp: "2015-10-25T00:00:00+01:00"},
		{zone: "Europe/London", d: New(2015, time.October, 25), c: clock.Noon, exp: "2015-10-25T12:00:00Z"},
		// the change has already happened by midnight UTC
		{zone: "Australia/Sydney", d: New(2015, time.October, 4), c: 0, exp: "2015-10-04T00:00:00+10:00"},
		{zone: "Australia/Sydney", d: New(2015, time.October, 4), c: clock.Noon, exp: "2015-10-04T12:00:00+11:00"},
		{zone: "Australia/Sydney", d: New(2015, time.April, 5), c: 0, exp: "2015-04-05T00:00:00+11:00"},
		{zone: "America/New_York", d: New(2015, time.March, 8), c: 0, exp: "2015-03-08T00:00:00-05:00"},
		{zone: "America/New_York", d: New(2015, time.March, 8), c: clock.Noon, exp: "2015-03-08T12:00:00-04:00"},
		// midnight itself is skipped
		{zone: "America/Sao_Paulo", d: New(2015, time.October, 18), c: 0, exp: "2015-10-18T01:00:00-02:00"},
		{zone: "Asia/Beirut", d: New(2015, time.March, 29), c: 0, exp: "2015-03-29T01:00:00+03:00"},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("%d %s %s %s", i, c.zone, c.d, c.c), func(t *testing.T) {
			loc, err := time.LoadLocation(c.zone)
			if err != nil {
				t.Fatal(err)
			}
			got := c.d.Time(c.c, loc).Format(time.RFC3339Nano)
			if got != c.exp {
				t.Errorf("%d: %v.Time(%v, %s) == %s, want %s", i, c.d, c.c, c.zone, got, c.exp)
			}
		})
	}
}

func TestDate_LastDayOfMonth(t *testing.T) {
	cases := []struct {
		d   Date
		exp int
	}{
		{d: New(2005, time.January, 15), exp: 31},
		{d: New(2006, time.June, 15), exp: 30},
		{d: New(1971, time.February, 5), exp: 28},
		{d: New(1972, time.February, 5), exp: 29},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("%d %s", i, c.d), func(t *testing.T) {
			ld := c.d.LastDayOfMonth()
			if ld != c.exp {
				t.Errorf("%d: want %d, got %d", i, c.exp, ld)
			}
		})
	}
}

func TestPredicates(t *testing.T) {
	// The list of case dates must be sorted in ascending order
	cases := []struct {
		d Date
	}{
		{New(-1234, time.February, 5)},
		{New(0, time.April, 12)},
		{New(1, time.January, 1)},
		{New(1946, time.February, 4)},
		{New(1970, time.January, 1)},
		{New(1976, time.April, 1)},
		{New(1999, time.December, 1)},
		{New(1111111, time.June, 21)},
	}
	for i, ci := range cases {
		di := ci.d
		for j, cj := range cases {
			dj := cj.d
			testPredicate(t, di, dj, di == dj, i == j, "==")
			testPredicate(t, di, dj, di != dj, i != j, "!=")
		}
	}
}

func testPredicate(t *testing.T, di, dj Date, p, q bool, m string) {
	if p != q {
		t.Errorf("%s(%v, %v) == %v, want %v\n%v", m, di, dj, p, q, debug.Stack())
	}
}

func TestDate_AddDate(t *testing.T) {
	cases := []struct {
		d                   Date
		years, months, days int
		expected            Date
	}{
		{d: New(1970, time.January, 1), years: 1, months: 2, days: 3, expected: New(1971, time.March, 4)},
		{d: New(1999, time.September, 28), years: 6, months: 4, days: 2, expected: New(2006, time.January, 30)},
		{d: New(1999, time.September, 28), days: 3, expected: New(1999, time.October, 1)},
		{d: New(1999, time.September, 28), months: 1, days: 3, expected: New(1999, time.October, 31)},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("%d %s", i, c.d), func(t *testing.T) {
			di := c.d
			dj := di.AddDate(c.years, c.months, c.days)
			if dj != c.expected {
				t.Errorf("%v AddDate(%v,%v,%v) == %v, want %v", di, c.years, c.months, c.days, dj, c.expected)
			}
			dk := dj.AddDate(-c.years, -c.months, -c.days)
			if dk != di {
				t.Errorf("%v AddDate(%v,%v,%v) == %v, want %v", dj, -c.years, -c.months, -c.days, dk, di)
			}
		})
	}
}

func TestDate_AddPeriod(t *testing.T) {
	cases := []struct {
		in       Date
		delta    period.Period
		expected Date
	}{
		{in: New(1970, time.January, 1), delta: period.NewYMWD(0, 0, 0, 0), expected: New(1970, time.January, 1)},
		{in: New(1971, time.January, 1), delta: period.NewYMWD(10, 0, 0, 0), expected: New(1981, time.January, 1)},
		{in: New(1972, time.January, 1), delta: period.NewYMWD(0, 10, 0, 0), expected: New(1972, time.November, 1)},
		{in: New(1972, time.January, 1), delta: period.NewYMWD(0, 24, 0, 0), expected: New(1974, time.January, 1)},
		{in: New(1973, time.January, 1), delta: period.NewYMWD(0, 0, 1, 0), expected: New(1973, time.January, 8)},
		{in: New(1973, time.January, 1), delta: period.NewYMWD(0, 0, 0, 10), expected: New(1973, time.January, 11)},
		{in: New(1973, time.January, 1), delta: period.NewYMWD(0, 0, 0, 365), expected: New(1974, time.January, 1)},
		{in: New(1973, time.January, 3), delta: period.NewYMWD(0, 0, 0, -2), expected: New(1973, time.January, 1)},
		{in: New(1974, time.January, 1), delta: period.NewHMS(1, 2, 3), expected: New(1974, time.January, 1)},
		{in: New(1975, time.January, 1), delta: period.NewHMS(24, 2, 3), expected: New(1975, time.January, 2)},
		{in: New(1975, time.January, 1), delta: period.NewHMS(0, 1440, 0), expected: New(1975, time.January, 2)},
		{in: New(1976, time.March, 1), delta: period.NewHMS(-1, 0, 0), expected: New(1976, time.March, 1)},
		{in: New(1976, time.March, 1), delta: period.NewHMS(-24, 0, 0), expected: New(1976, time.February, 29)},
		{in: New(1976, time.March, 1), delta: period.NewHMS(-24, -2, -3), expected: New(1976, time.February, 29)},
		{in: New(1977, time.January, 3), delta: period.New(0, 0, 0, -1, -1, 0, 0), expected: New(1977, time.January, 2)},
		{in: New(1977, time.January, 3), delta: period.New(0, 0, 0, 1, -1, 0, 0), expected: New(1977, time.January, 4)},
		{in: New(1977, time.January, 3), delta: period.New(0, 0, 0, -1, 1, 0, 0), expected: New(1977, time.January, 2)},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("%d %s", i, c.in), func(t *testing.T) {
			out := c.in.AddPeriod(c.delta)
			if out != c.expected {
				t.Errorf("%d: %v.AddPeriod(%v) == %v, want %v", i, c.in, c.delta, out, c.expected)
			}
		})
	}
}
