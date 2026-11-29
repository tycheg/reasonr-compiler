package model

import (
	"time"
	_ "time/tzdata" // zone names are checked against the database built into the binary
)

// ValidZone reports whether name is an IANA time zone name (plan 0028).
func ValidZone(name string) bool {
	if name == "" || name == "Local" {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}
