package core

// ResourceRef is Appendix A's reference to a resource by type and name,
// stubbed here so Appendix B compiles.
type ResourceRef struct {
	Type string
	Name string
}

// String returns "type.name".
func (r ResourceRef) String() string { return r.Type + "." + r.Name }

// LifecycleStatus is Appendix A's resource lifecycle state.
type LifecycleStatus int

const (
	// StatusUnknown is the zero value: an unset status is never mistaken for a real one.
	StatusUnknown LifecycleStatus = iota
	// Active indicates the resource is actively managed.
	Active
	// Destroying indicates the resource is scheduled for deletion.
	Destroying
)

// String returns the status name.
func (s LifecycleStatus) String() string {
	switch s {
	case StatusUnknown:
		return "unknown"
	case Active:
		return "active"
	case Destroying:
		return "destroying"
	default:
		return "unknown"
	}
}
