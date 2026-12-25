package users

import (
	"errors"
	"sync"
	"time"
	_ "time/tzdata" // the zone database inside the binary: slim Docker images have none
)

// DefaultTimezone is used when the client does not send one: the product
// starts in Russia.
const DefaultTimezone = "Europe/Moscow"

var ErrInvalidTimezone = errors.New("unknown time zone")

var locations sync.Map // name → *time.Location

// Location loads the time zone with the given IANA name, such as "Asia/Almaty".
// Results are cached: time.LoadLocation reads the zone database every call.
func Location(name string) (*time.Location, error) {
	if loc, ok := locations.Load(name); ok {
		return loc.(*time.Location), nil
	}
	// "" and "Local" would mean the server's zone, not the user's.
	if name == "" || name == "Local" {
		return nil, ErrInvalidTimezone
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, ErrInvalidTimezone
	}
	locations.Store(name, loc)
	return loc, nil
}

// ValidTimezone reports whether name is a known IANA time zone.
func ValidTimezone(name string) bool {
	_, err := Location(name)
	return err == nil
}
