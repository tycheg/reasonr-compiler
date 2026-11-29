package vm

import (
	"sync"
	"time"
	_ "time/tzdata" // the zone database is built into the binary: results depend only on it

	"github.com/tycheg/reasonr-compiler/internal/model"
)

// zones caches loaded locations by IANA name.
var zones sync.Map

// zoneOf returns the location of an IANA zone name; "" is UTC (the zero value
// of a field that is not set).
func zoneOf(name string) (*time.Location, error) {
	if name == "" || name == "UTC" {
		return time.UTC, nil
	}
	if l, ok := zones.Load(name); ok {
		return l.(*time.Location), nil
	}
	if name == "Local" {
		return nil, ErrInvalidZone
	}
	l, err := time.LoadLocation(name)
	if err != nil {
		return nil, ErrInvalidZone
	}
	zones.Store(name, l)
	return l, nil
}

func inZone(r *run, at, zone model.Value) (time.Time, error) {
	loc, err := zoneOf(r.a.Text(zone))
	if err != nil {
		return time.Time{}, err
	}
	return at.Timestamp().In(loc), nil
}

// isoWeekday is the ISO number of a weekday: 1 is Monday, 7 is Sunday.
func isoWeekday(d time.Weekday) int64 {
	if d == time.Sunday {
		return 7
	}
	return int64(d)
}

// localInstant is the instant of a local date and time in a zone. A wall time
// in a gap (clocks moved forward) moves forward by the gap; a wall time in an
// overlap (clocks moved back) is the first of the two instants.
func localInstant(day time.Time, tod time.Duration, loc *time.Location) time.Time {
	wall := day.Add(tod).Unix() // the wall clock read as UTC
	offset := func(unix int64) int64 {
		_, o := time.Unix(unix, 0).In(loc).Zone()
		return int64(o)
	}
	before, after := offset(wall-86400), offset(wall+86400)
	var best int64
	found := false
	for _, o := range []int64{before, after} {
		i := wall - o
		if offset(i) == o && (!found || i < best) {
			best, found = i, true
		}
	}
	if !found {
		best = wall - before
	}
	return time.Unix(best, int64(tod%time.Second)).UTC()
}

// addMonths adds n months to a date; a day past the end of the month is the
// last day of the month (January 31 plus a month is February 28 or 29).
func addMonths(d model.Value, n int64) model.Value {
	t := d.Date()
	y, m := t.Year(), int64(t.Month())-1+n
	y += int(floorDiv(m, 12))
	m = m - floorDiv(m, 12)*12
	month := time.Month(m + 1)
	last := time.Date(y, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	day := t.Day()
	if day > last {
		day = last
	}
	return model.Date(y, month, day)
}
