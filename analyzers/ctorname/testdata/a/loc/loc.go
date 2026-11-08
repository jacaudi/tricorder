package loc

// Loc is a location.
type Loc struct{}

// NewLoc would be advised to be New, but Use declares a New that the call hides.
func NewLoc() *Loc { return &Loc{} }

// Use shadows New in a nested scope.
func Use() int {
	New := 1
	_ = NewLoc()
	return New
}
