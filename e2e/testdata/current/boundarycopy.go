package fixture

// boundarycopyTrip holds bookings.
type boundarycopyTrip struct {
	bookings []string
}

// SetBookings keeps the caller's slice; boundarycopy wants a copy stored.
func (t *boundarycopyTrip) SetBookings(b []string) {
	t.bookings = b
}
