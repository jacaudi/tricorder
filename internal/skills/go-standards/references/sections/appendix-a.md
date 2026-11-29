## Appendix A: Iota Enum Reference

**Referenced by:** §4.2 (iota enums), §3 (package namespacing)

This shows the core types for a resource management library: interfaces, iota enums with Stringer, and value types.

```go
package core

import (
    "context"
    "fmt"
)

// Resource is the base interface for all managed resources.
type Resource interface {
    // Type returns the resource type identifier (e.g., "compute_instance").
    Type() string
    // Name returns the unique name of this resource within its type.
    Name() string
}

// ResourceWithFields exposes displayable fields for plan output.
type ResourceWithFields interface {
    Resource
    // Fields returns field name -> value pairs for display.
    // Sensitive fields should be redacted (e.g., "****").
    Fields() map[string]any
}

// Reconciler defines the CRUD lifecycle for a managed resource.
type Reconciler interface {
    Create(ctx context.Context) (id string, err error)
    Read(ctx context.Context, id string) (any, error)
    Update(ctx context.Context, id string) (string, error)
    Delete(ctx context.Context, id string) error
}

// ReconcilerWithValidate adds static validation before operations.
type ReconcilerWithValidate interface {
    Reconciler
    Validate(ctx context.Context) error
}

// LifecycleStatus represents the current lifecycle state of a resource.
type LifecycleStatus int

const (
    // StatusUnknown is the zero value: an unset status is never mistaken for a real one (§4.2).
    StatusUnknown LifecycleStatus = iota
    // Active indicates the resource is actively managed.
    Active
    // Destroying indicates the resource is scheduled for deletion.
    Destroying
    // Abandoned indicates the resource is unmanaged but not deleted.
    Abandoned
    // Tainted indicates the resource should be recreated.
    Tainted
)

// String returns the string representation of a LifecycleStatus.
func (s LifecycleStatus) String() string {
    switch s {
    case StatusUnknown:
        return "unknown"
    case Active:
        return "active"
    case Destroying:
        return "destroying"
    case Abandoned:
        return "abandoned"
    case Tainted:
        return "tainted"
    default:
        return "unknown"
    }
}

// MarshalText encodes the status as its name, so every encoding carries the
// string form (§4.2).
func (s LifecycleStatus) MarshalText() ([]byte, error) {
    if s < StatusUnknown || s > Tainted {
        return nil, fmt.Errorf("invalid lifecycle status %d", int(s))
    }
    return []byte(s.String()), nil
}

// UnmarshalText decodes a status name and rejects unknown names.
func (s *LifecycleStatus) UnmarshalText(text []byte) error {
    for c := range Tainted + 1 {
        if c.String() == string(text) {
            *s = c
            return nil
        }
    }
    return fmt.Errorf("unknown lifecycle status %q", text)
}

// Mutability describes how a field can be changed after creation.
type Mutability int

const (
    // Mutable fields can be updated in-place.
    Mutable Mutability = iota
    // Immutable fields require resource replacement to change.
    Immutable
    // Computed fields are set by the provider, not the user.
    Computed
)

// String returns the string representation of a Mutability.
func (m Mutability) String() string {
    switch m {
    case Mutable:
        return "mutable"
    case Immutable:
        return "immutable"
    case Computed:
        return "computed"
    default:
        return "unknown"
    }
}

// MarshalText encodes the mutability as its name (§4.2).
func (m Mutability) MarshalText() ([]byte, error) {
    if m < Mutable || m > Computed {
        return nil, fmt.Errorf("invalid mutability %d", int(m))
    }
    return []byte(m.String()), nil
}

// UnmarshalText decodes a mutability name and rejects unknown names.
func (m *Mutability) UnmarshalText(text []byte) error {
    for c := range Computed + 1 {
        if c.String() == string(text) {
            *m = c
            return nil
        }
    }
    return fmt.Errorf("unknown mutability %q", text)
}

// ResourceRef is a reference to a resource by type and name.
type ResourceRef struct {
    Type string
    Name string
}

// String returns "type.name" for display.
func (r ResourceRef) String() string {
    return r.Type + "." + r.Name
}

// Edge represents a dependency between two resources.
type Edge struct {
    From ResourceRef
    To   ResourceRef
}

// Inventory tracks managed resources and their provider-assigned IDs.
type Inventory struct {
    Resources map[ResourceRef]InventoryEntry
}

// InventoryEntry represents a single resource in the inventory.
type InventoryEntry struct {
    ID     string
    Status LifecycleStatus
}

// NewInventory creates a new empty Inventory.
func NewInventory() *Inventory {
    return &Inventory{
        Resources: make(map[ResourceRef]InventoryEntry),
    }
}
```

---

