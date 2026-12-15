package docks

// YOUR CODE GOES HERE. Replace each "TODO" body.

// MinDocks returns the fewest docks needed so that no dock has two
// bookings at the same time. A booking ending at 10:00 and one starting
// at 10:00 can share a dock.
func MinDocks(bookings []Booking) int {
	// TODO level 1
	return -1
}

// AssignDocks returns a slice the same length as bookings.
// result[i] is the dock number (1, 2, 3, ...) for bookings[i].
// It must use exactly MinDocks(bookings) docks and never double-book a dock.
func AssignDocks(bookings []Booking) []int {
	// TODO level 2
	return nil
}

// PeakWindow returns the first time window when the most docks are busy:
// the moment the count first reaches its highest, the moment it drops
// again, and that highest count. Return 0, 0, 0 for no bookings.
func PeakWindow(bookings []Booking) (from, to, count int) {
	// TODO level 3
	return 0, 0, 0
}
