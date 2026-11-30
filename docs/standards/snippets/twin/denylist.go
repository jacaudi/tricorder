// This file is the twin of allowlist.go: go-standards §8.5, twins by design.
// doc:begin

//nolint:dupl // twin of allowlist.go by design (same API, other noun); TestDenylistAllowlistStayInStep keeps them in step
package twin

// doc:end

import (
	"errors"
	"fmt"
	"slices"
)

// errEmptyDenylistDomain reports an empty domain given to a denylist.
var errEmptyDenylistDomain = errors.New("denylist: empty domain")

// DenylistService manages a profile's denylist of domains.
type DenylistService struct {
	domains []string
}

// Add adds domain to a denylist once.
func (s *DenylistService) Add(domain string) error {
	if domain == "" {
		return errEmptyDenylistDomain
	}
	if slices.Contains(s.domains, domain) {
		return fmt.Errorf("denylist: %q is already listed", domain)
	}
	s.domains = append(s.domains, domain)
	return nil
}

// Remove removes domain from a denylist.
func (s *DenylistService) Remove(domain string) error {
	i := slices.Index(s.domains, domain)
	if i < 0 {
		return fmt.Errorf("denylist: %q is not listed", domain)
	}
	s.domains = slices.Delete(s.domains, i, i+1)
	return nil
}

// Has reports whether domain is in a denylist.
func (s *DenylistService) Has(domain string) bool {
	return slices.Contains(s.domains, domain)
}

// Domains returns a copy of the domains in a denylist.
func (s *DenylistService) Domains() []string { return slices.Clone(s.domains) }
