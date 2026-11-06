// Package up084 shows slices and maps crossing an API boundary without a copy.
package up084

// Trip holds bookings.
type Trip struct {
	bookings []string
	counts   map[string]int
}

// SetBookings stores b.
func (t *Trip) SetBookings(b []string) { t.bookings = b } // UP-84: stores caller's slice without copying

// Counts returns the booking counts.
func (t *Trip) Counts() map[string]int { return t.counts } // UP-84 not reported (D192): no lock held (control; see snapshot.go)

// Bookings returns the number of bookings.
func (t *Trip) Bookings() int { return len(t.bookings) }
