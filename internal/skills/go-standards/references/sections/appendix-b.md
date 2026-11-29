## Appendix B: Structured Errors

**Referenced by:** §4.4 (errors)

This shows a family of typed errors: operation errors with `Unwrap()` for chaining, lifecycle errors, and structured validation errors suitable for JSON marshaling.

```go
package core

import (
	"fmt"
	"strings"
)

// OperationError represents a failure during a resource operation.
type OperationError struct {
	Resource  ResourceRef
	Operation string // "create", "read", "update", "delete"
	Cause     error
}

// Error describes the failed operation and its cause.
func (e *OperationError) Error() string {
	return fmt.Sprintf("%s failed for %s: %v", e.Operation, e.Resource, e.Cause)
}

// Unwrap returns the underlying cause for errors.Is and errors.As.
func (e *OperationError) Unwrap() error { return e.Cause }

// LifecycleError represents an invalid state transition.
type LifecycleError struct {
	Resource      ResourceRef
	CurrentStatus LifecycleStatus
	TargetStatus  LifecycleStatus
	Reason        string
}

// Error describes the rejected transition.
func (e *LifecycleError) Error() string {
	return fmt.Sprintf("lifecycle error for %s: cannot transition from %s to %s: %s",
		e.Resource, e.CurrentStatus, e.TargetStatus, e.Reason)
}

// ValidationError collects multiple validation issues.
type ValidationError struct {
	Issues []ValidationIssue
}

// ValidationIssue describes a single validation problem.
type ValidationIssue struct {
	Resource *ResourceRef
	Type     ValidationIssueType
	Message  string
}

// ValidationIssueType categorizes validation issues.
type ValidationIssueType int

const (
	// CyclicDependency means resources depend on each other in a cycle.
	CyclicDependency ValidationIssueType = iota
	// MissingDependency means a referenced resource does not exist.
	MissingDependency
	// DuplicateResource means two resources share a type and name.
	DuplicateResource
	// InvalidReference means a reference cannot be resolved.
	InvalidReference
	// InvalidConfiguration means a resource's configuration is invalid.
	InvalidConfiguration
)

// String returns a string representation of the issue type.
func (t ValidationIssueType) String() string {
	switch t {
	case CyclicDependency:
		return "cyclic_dependency"
	case MissingDependency:
		return "missing_dependency"
	case DuplicateResource:
		return "duplicate_resource"
	case InvalidReference:
		return "invalid_reference"
	case InvalidConfiguration:
		return "invalid_configuration"
	default:
		return "unknown"
	}
}

// MarshalText encodes the issue type as its name, so every encoding carries
// the string form (§4.2).
func (t ValidationIssueType) MarshalText() ([]byte, error) {
	if t < CyclicDependency || t > InvalidConfiguration {
		return nil, fmt.Errorf("invalid validation issue type %d", int(t))
	}
	return []byte(t.String()), nil
}

// UnmarshalText decodes an issue type name and rejects unknown names.
func (t *ValidationIssueType) UnmarshalText(text []byte) error {
	for c := range InvalidConfiguration + 1 {
		if c.String() == string(text) {
			*t = c
			return nil
		}
	}
	return fmt.Errorf("unknown validation issue type %q", text)
}

// Error lists every issue, one per line when there is more than one.
func (e *ValidationError) Error() string {
	if len(e.Issues) == 0 {
		return "validation error: no issues specified"
	}
	if len(e.Issues) == 1 {
		issue := e.Issues[0]
		if issue.Resource != nil {
			return fmt.Sprintf("validation error for %s: [%s] %s",
				issue.Resource, issue.Type, issue.Message)
		}
		return fmt.Sprintf("validation error: [%s] %s", issue.Type, issue.Message)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "validation error: %d issues found:\n", len(e.Issues))
	for i, issue := range e.Issues {
		if issue.Resource != nil {
			fmt.Fprintf(&sb, "  %d. %s: [%s] %s", i+1, issue.Resource, issue.Type, issue.Message)
		} else {
			fmt.Fprintf(&sb, "  %d. [%s] %s", i+1, issue.Type, issue.Message)
		}
		if i < len(e.Issues)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}
```

---

