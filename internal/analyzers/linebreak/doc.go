// Package linebreak reports line-broken function signatures, if/for/switch
// headers and case lists (Google style: function formatting, conditionals and
// loops; Phase 5dg addendum §5.10, D218). Whitespace's multi-if and multi-func
// are not enabled (D216): they accept the break and ask for a blank line.
package linebreak
