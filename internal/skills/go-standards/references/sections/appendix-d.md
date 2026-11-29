## Appendix D: Fluent Builder

**Referenced by:** §5.2 (fluent builder)

This shows a deployment builder: `New*` returns the builder, method calls configure it and record the first invalid input, and `Build()` finalizes, returning that error.

```go
package workload

import (
    "errors"
    "fmt"
)

// Deployment represents a container deployment specification.
type Deployment struct {
    name     string
    image    string
    replicas int
    ports    map[string]int
}

// DeploymentBuilder constructs a Deployment via a fluent API. A chain method
// that gets invalid input records the first error, and Build returns it
// (sticky error, §5.2); the chain itself never returns an error.
type DeploymentBuilder struct {
    d   Deployment
    err error
}

// NewDeployment starts building a deployment with the given name.
func NewDeployment(name string) *DeploymentBuilder {
    return &DeploymentBuilder{
        d: Deployment{
            name:     name,
            replicas: 1,
            ports:    make(map[string]int),
        },
    }
}

// Image sets the container image.
func (b *DeploymentBuilder) Image(image string) *DeploymentBuilder {
    if image == "" {
        b.fail(errors.New("image must not be empty"))
    }
    b.d.image = image
    return b
}

// Replicas sets the desired replica count.
func (b *DeploymentBuilder) Replicas(n int) *DeploymentBuilder {
    if n < 1 {
        b.fail(fmt.Errorf("replicas must be at least 1, got %d", n))
    }
    b.d.replicas = n
    return b
}

// Port adds a named port mapping.
func (b *DeploymentBuilder) Port(name string, port int) *DeploymentBuilder {
    if _, dup := b.d.ports[name]; dup {
        b.fail(fmt.Errorf("port %q is already mapped", name))
    }
    b.d.ports[name] = port
    return b
}

// fail records err unless an earlier error is already recorded.
func (b *DeploymentBuilder) fail(err error) {
    if b.err == nil {
        b.err = err
    }
}

// Build returns the constructed Deployment, or the first error the chain
// recorded. The builder should not be reused.
func (b *DeploymentBuilder) Build() (Deployment, error) {
    if b.err != nil {
        return Deployment{}, fmt.Errorf("build deployment %q: %w", b.d.name, b.err)
    }
    return b.d, nil
}
```

---

