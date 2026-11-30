// This file is the twin of denylist.go: go-standards §8.5, twins by design.
// doc:begin

//nolint:dupl // twin of denylist.go by design (same API, other noun); TestDenylistAllowlistStayInStep keeps them in step
package twin

// doc:end

import (
	"errors"
	"fmt"
	"slices"
)

// errEmptyAllowlistDomain reports an empty domain given to an allowlist.
var errEmptyAllowlistDomain = errors.New("allowlist: empty domain")

// AllowlistService manages a profile's allowlist of domains.
type AllowlistService struct {
	domains []string
}

// Add adds domain to an allowlist once.
func (s *AllowlistService) Add(domain string) error {
	if domain == "" {
		return errEmptyAllowlistDomain
	}
	if slices.Contains(s.domains, domain) {
		return fmt.Errorf("allowlist: %q is already listed", domain)
	}
	s.domains = append(s.domains, domain)
	return nil
}

// Remove removes domain from an allowlist.
func (s *AllowlistService) Remove(domain string) error {
	i := slices.Index(s.domains, domain)
	if i < 0 {
		return fmt.Errorf("allowlist: %q is not listed", domain)
	}
	s.domains = slices.Delete(s.domains, i, i+1)
	return nil
}

// Has reports whether domain is in an allowlist.
func (s *AllowlistService) Has(domain string) bool {
	return slices.Contains(s.domains, domain)
}

// Domains returns a copy of the domains in an allowlist.
func (s *AllowlistService) Domains() []string { return slices.Clone(s.domains) }
