// Package up015 shows variable names repeating their type.
package up015

// Project is a fixture type.
type Project struct{ name string }

// Describe returns a description.
func Describe(p *Project, suffix string) string {
	nameString := p.name + suffix // UP-15: nameString string
	primaryProject := p           // UP-15: primaryProject *Project
	return nameString + primaryProject.name
}
