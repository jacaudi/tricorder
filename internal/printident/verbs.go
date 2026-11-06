package printident

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Verb is one directive of a format that takes an operand.
type Verb struct {
	R     rune // the verb, such as 'w'
	Arg   int  // the index of the operand it takes
	End   int  // the byte offset just past it
	Sharp bool // its flags include #, as in %#v
}

// scanner walks a format as fmt does, tracking the operand each directive
// takes.
type scanner struct {
	format    string
	nargs     int
	i         int  // the next byte
	arg       int  // the next operand
	reordered bool // an explicit index was used, so unused operands are fine
	bad       bool
}

// Verbs returns the directives of format that take an operand, in order. It
// reports false when format does not match nargs operands, the cases fmt
// prints as an error: a directive with no verb, a bad [n] index, a verb or
// a * width or precision with no operand left, or operands left over when
// no explicit index was used.
func Verbs(format string, nargs int) ([]Verb, bool) {
	s := &scanner{format: format, nargs: nargs}
	var verbs []Verb
	for {
		pct := strings.IndexByte(format[s.i:], '%')
		if pct < 0 {
			break
		}
		s.i += pct + 1
		r, sharp := s.directive()
		if s.bad {
			return nil, false
		}
		if r != '%' {
			verbs = append(verbs, Verb{R: r, Arg: s.arg - 1, End: s.i, Sharp: sharp})
		}
	}
	if !s.reordered && s.arg != nargs {
		return nil, false
	}
	return verbs, true
}

// directive reads one directive, from just after its % through its verb,
// and returns the verb and whether its flags include #. Every verb but %%
// takes the next operand.
func (s *scanner) directive() (rune, bool) {
	rest := s.format[s.i:]
	flags := rest[:len(rest)-len(strings.TrimLeft(rest, "#0+- "))]
	s.i += len(flags)
	s.index()
	s.number()
	if strings.HasPrefix(s.format[s.i:], ".") {
		s.i++
		s.index()
		s.number()
	}
	s.index()
	r, size := utf8.DecodeRuneInString(s.format[s.i:])
	if size == 0 {
		s.bad = true
		return r, false
	}
	s.i += size
	if r != '%' {
		s.take()
	}
	return r, strings.Contains(flags, "#")
}

// index reads an explicit operand index, [n], which makes operand n the
// next one.
func (s *scanner) index() {
	rest, ok := strings.CutPrefix(s.format[s.i:], "[")
	if !ok {
		return
	}
	digits, _, found := strings.Cut(rest, "]")
	n, err := strconv.Atoi(digits)
	if !found || err != nil || strings.ContainsAny(digits, "+-") || n < 1 || n > s.nargs {
		s.bad = true
		return
	}
	s.arg, s.reordered = n-1, true
	s.i += len(digits) + 2
}

// number reads a width or precision: * takes an operand, digits take none.
func (s *scanner) number() {
	if strings.HasPrefix(s.format[s.i:], "*") {
		s.i++
		s.take()
		return
	}
	for s.i < len(s.format) && '0' <= s.format[s.i] && s.format[s.i] <= '9' {
		s.i++
	}
}

// take uses the next operand.
func (s *scanner) take() {
	if s.arg >= s.nargs {
		s.bad = true
	}
	s.arg++
}
