package text

import "strconv"

// Place is where a floor stands in its building: its index, 0 the ground floor,
// and how many floors the building has.
type Place struct {
	Index, Floors int
}

// compactHMS is secs as a compact whole-unit age: hours and minutes, or
// under a minute.
func compactHMS(secs uint64) string {
	switch {
	case secs >= 3600:
		return strconv.FormatUint(secs/3600, 10) + "h" + strconv.FormatUint(secs%3600/60, 10) + "m"
	case secs >= 60:
		return strconv.FormatUint(secs/60, 10) + "m"
	}
	return "<1m"
}
