// Package xb renders a page through both template packages.
package xb

import (
	"html/template"
	texttemplate "text/template"
)

// Render returns the page and its plain-text form.
func Render(name string) (*template.Template, *texttemplate.Template) {
	return template.New(name), texttemplate.New(name)
}
