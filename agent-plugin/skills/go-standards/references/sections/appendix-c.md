## Appendix C: Functional Options

**Referenced by:** §5.1 (functional options)

This shows a scheduler with functional options: sane defaults, `With*` option functions, and a zero-arg constructor that produces a working instance.

```go
package core

// ReconcilerFactory creates a reconciler for a given resource.
type ReconcilerFactory func(ref ResourceRef, resource Resource) (Reconciler, bool)

// Scheduler coordinates resource operations with dependency ordering.
type Scheduler struct {
    inventory *Inventory
    factory   ReconcilerFactory
}

// SchedulerOption configures a Scheduler.
type SchedulerOption func(*Scheduler)

// WithInventory sets the inventory for the scheduler.
func WithInventory(inv *Inventory) SchedulerOption {
    return func(s *Scheduler) {
        s.inventory = inv
    }
}

// WithReconcilerFactory sets a custom reconciler factory.
func WithReconcilerFactory(factory ReconcilerFactory) SchedulerOption {
    return func(s *Scheduler) {
        s.factory = factory
    }
}

// NewScheduler creates a new Scheduler with the given options.
// The zero-arg call produces a working instance with sane defaults.
func NewScheduler(opts ...SchedulerOption) *Scheduler {
    s := &Scheduler{
        inventory: NewInventory(),
    }
    for _, opt := range opts {
        opt(s)
    }
    return s
}

// Inventory returns the scheduler's inventory.
func (s *Scheduler) Inventory() *Inventory {
    return s.inventory
}
```

---

