// Package xa renders a page through both template packages.
package xa

import (
	"html/template"
	ttemplate "text/template"
)

// Render returns the page and its plain-text form.
func Render(name string) (*template.Template, *ttemplate.Template) {
	return template.New(name), ttemplate.New(name)
}
