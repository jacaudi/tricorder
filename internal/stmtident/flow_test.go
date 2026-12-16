package stmtident

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/cfg"
)

// TestGraphNamesEveryJump pins the walk that names jumps (Graph.jumps)
// against go/cfg's builder: for every jump, exactly one block ends with it,
// and that block's one successor is the jump's target, found from the AST
// alone.
func TestGraphNamesEveryJump(t *testing.T) {
	bodies := []string{
		"for { if x > 0 { break }; continue }",
		"l: for { for { break l }; continue l }",
		"for i := 0; i < x; i++ { if i > 1 { continue }; break }",
		"for x > 0 { continue }",
		"for i := range 3 { if i > 0 { continue }; break }",
		"switch x { case 1: break; case 2: fallthrough; default: break }",
		"switch x { default: fallthrough; case 1: break }",
		"var i any = x; switch y := i.(type) { case int, string: _ = y; break; default: break }",
		"var i any = x; switch i.(type) { default: break }",
		"var c chan int; select { case <-c: break; default: break }",
		"select { default: break }",
		"for { var c chan int; select { case <-c: continue; case c <- 1: break; default: continue } }",
		"goto l; l: x++",
		"l: x++; if x > 0 { goto l }",
		"const k = 1; type t int; goto l; l:",
		"for { l: {}; if x > 0 { goto l }; break }",
		"return; goto l; l: x++",
		"for { if x > 0 { panic(x) }; (panic(x)); break }",
		"s: switch x { case 1: for { break s } }",
		"r: for range 3 { switch { case x > 0: continue r; default: break r } }",
	}
	for _, body := range bodies {
		file, block, info := parseBody(t, body)
		g := newGraph(info, block)
		ast.Inspect(block, func(n ast.Node) bool {
			br, ok := n.(*ast.BranchStmt)
			if !ok {
				return true
			}
			var from []*cfg.Block
			for b, j := range g.jumps {
				if j == br {
					from = append(from, b)
				}
			}
			want := astTarget(g, file, br)
			if len(from) != 1 || len(from[0].Succs) != 1 || from[0].Succs[0] != want {
				t.Errorf("%q: the %s at offset %d ends blocks %v, want one block whose one successor is %v", body, br.Tok, br.Pos(), from, want)
			}
			return true
		})
	}
}

// astTarget returns the block br jumps to, found from the AST of file.
func astTarget(g *Graph, file *ast.File, br *ast.BranchStmt) *cfg.Block {
	path, _ := astutil.PathEnclosingInterval(file, br.Pos(), br.End())
	var labeled *ast.LabeledStmt
	ast.Inspect(file, func(n ast.Node) bool {
		if ls, ok := n.(*ast.LabeledStmt); ok && br.Label != nil && ls.Label.Name == br.Label.Name {
			labeled = ls
		}
		return labeled == nil
	})
	cont := br.Tok == token.CONTINUE
	target := func(n ast.Node) *cfg.Block {
		switch s := n.(type) {
		case *ast.ForStmt:
			switch {
			case !cont:
				return g.block(cfg.KindForDone, s)
			case s.Post != nil:
				return g.block(cfg.KindForPost, s)
			case s.Cond != nil:
				return g.block(cfg.KindForLoop, s)
			}
			return g.block(cfg.KindForBody, s)
		case *ast.RangeStmt:
			if cont {
				return g.block(cfg.KindRangeLoop, s)
			}
			return g.block(cfg.KindRangeDone, s)
		case *ast.SwitchStmt:
			if !cont {
				return g.block(cfg.KindSwitchDone, s)
			}
		case *ast.TypeSwitchStmt:
			if !cont {
				return g.block(cfg.KindSwitchDone, s)
			}
		case *ast.SelectStmt:
			if !cont {
				return g.block(cfg.KindSelectDone, s)
			}
		}
		return nil
	}
	switch {
	case br.Tok == token.GOTO:
		return g.block(cfg.KindLabel, labeled)
	case br.Tok == token.FALLTHROUGH:
		clauses, _ := Body(path[2])
		clause, _ := path[1].(ast.Stmt)
		return g.block(cfg.KindSwitchCaseBody, clauses[slices.Index(clauses, clause)+1])
	case labeled != nil:
		return target(labeled.Stmt)
	}
	for _, n := range path[1:] {
		if b := target(n); b != nil {
			return b
		}
	}
	return nil
}

// prepare returns the graph of body and the region of the test's resource:
// x = 0 takes it (the first such statement; the region is the rest of its
// list), g() releases it and defer g() defers its release. checked is the
// index in the region of Region.Checked, or -1.
func prepare(t *testing.T, body string, checked int) (*Graph, Region) {
	t.Helper()
	_, block, info := parseBody(t, body)
	r := Region{Start: []Fact{{Open: true}}, Transfer: testTransfer}
	Lists(block, func(list []ast.Stmt) {
		for i, s := range list {
			if a, ok := Unlabel(s).(*ast.AssignStmt); ok && r.Taken == nil && types.ExprString(a.Rhs[0]) == "0" {
				r.Taken, r.Rest = a, list[i+1:]
			}
		}
	})
	if checked >= 0 {
		r.Checked = r.Rest[checked]
	}
	return newGraph(info, block), r
}

func testTransfer(n ast.Node, f Fact) (Fact, bool) {
	switch n := n.(type) {
	case *ast.ExprStmt:
		if isG(n.X) {
			f.Open = false
		}
	case *ast.DeferStmt:
		if isG(n.Call) && f.Deferred == nil {
			f.Deferred = n
		}
	}
	return f, true
}

func isG(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	return ok && types.ExprString(call.Fun) == "g"
}

// held formats Held's verdict on body as kind@line, end for the region's
// end, parked for a resource held for good (Verdict.Parked), or "" when the
// resource is released; +loop when Verdict.Loop.
func held(t *testing.T, body string, checked int) string {
	t.Helper()
	g, r := prepare(t, body, checked)
	v := g.Held(r)
	s := ""
	switch {
	case !v.Held:
	case v.Parked:
		s = "parked"
	case v.Pos == token.NoPos:
		s = "end"
	default:
		s = fmt.Sprintf("%s@%d", v.Kind, line(body, v.Pos))
	}
	if v.Loop {
		s += "+loop"
	}
	return s
}

// line returns the line of p in parseBody's file of body.
func line(body string, p token.Pos) int {
	src := "package p\nfunc g() {}\nfunc f(x int) {\n" + body + "\n}\n"
	return strings.Count(src[:p-1], "\n") + 1
}

func TestRegion(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"falls_off_its_end", "x = 0; x++", "end"},
		{"released", "x = 0; g()", ""},
		{"return_before_the_release", "x = 0; if x > 0 { return }; g()", "return@4"},
		{"panic", "x = 0; panic(x)", "panic@4"},
		{"deferred_release_covers_a_return", "x = 0; defer g(); return", ""},
		{"deferred_release_at_the_end_of_an_iteration", "for { x = 0; defer g(); x++ }", "end+loop"},
		{"deferred_release_before_a_return_in_a_loop", "for { x = 0; defer g(); return }", ""},
		{"deferred_release_before_a_continue", "for { x = 0; defer g(); if x > 0 { continue }; return }", "continue@4+loop"},
		{"deferred_release_before_a_break", "for { x = 0; defer g(); break }", ""},
		{"break_out_of_the_region", "for { x = 0; if x > 0 { break }; g() }", "break@4+loop"},
		{"goto_loop_over_a_deferred_release", "again: x = 0; defer g(); if x > 0 { goto again }; return", "goto@4+loop"},
		// A break of the region's last loop goes to its end, not out of it.
		{"break_of_the_regions_last_loop", "x = 0; for { if x > 0 { break } }", "end"},
		{"break_of_a_loop_in_a_bare_block", "x = 0; { for { if x > 0 { break } } }", "end"},
		{"bare_block_around_the_take", "{ x = 0; x++ }; g()", "end"},
		{"take_last_in_its_list", "if x > 0 { x = 0 }; g()", "end"},
		// go/cfg sees no never-returning call in parentheses.
		{"parenthesised_panic_after_a_deferred_release", "for { x = 0; defer g(); (panic(x)) }", ""},
		// Never released, and no exit reached.
		{"endless_loop", "x = 0; for { x++ }", "parked"},
		{"empty_select", "x = 0; select {}", "parked"},
		{"select_whose_only_case_releases", "x = 0; var c chan int; select { case <-c: g() }; return", ""},
		{"endless_loop_after_a_deferred_release", "x = 0; defer g(); for { x++ }", ""},
		{"parks_in_one_branch_released_in_the_other", "x = 0; if x > 0 { select {} }; g()", "parked"},
		{"released_in_an_endless_loop", "x = 0; if x > 0 { goto in }; x++; in: g(); goto in", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := held(t, tt.body, -1); got != tt.want {
				t.Errorf("Held(%q) = %q, want %q", tt.body, got, tt.want)
			}
		})
	}
}

// debtTransfer is testTransfer with a debt, as lockdefer keeps one: g()
// while defer g() is pending owes it (Released), and x = 1 takes the
// resource again, which settles it.
func debtTransfer(n ast.Node, f Fact) (Fact, bool) {
	switch n := n.(type) {
	case *ast.ExprStmt:
		if isG(n.X) && f.Deferred != nil && f.Released == nil {
			f.Released = n
		}
	case *ast.AssignStmt:
		if types.ExprString(n.Rhs[0]) == "1" {
			f.Open, f.Released = true, nil
			return f, true
		}
	}
	return testTransfer(n, f)
}

// owes formats Held's verdict on body for a debt: owes@line of the g() that
// owes the deferred release (Verdict.Released), "held" when held instead,
// or "". The graph is that of the function, or literal, around x = 0.
func owes(t *testing.T, body string) string {
	t.Helper()
	file, block, info := parseBody(t, body)
	r := Region{Start: []Fact{{Open: true}}, Transfer: debtTransfer}
	Lists(block, func(list []ast.Stmt) {
		for i, s := range list {
			if a, ok := s.(*ast.AssignStmt); ok && r.Taken == nil && types.ExprString(a.Rhs[0]) == "0" {
				r.Taken, r.Rest = a, list[i+1:]
			}
		}
	})
	v := NewGraphs(info).Of(file, r.Taken).Held(r)
	switch {
	case v.Held:
		return "held"
	case v.Released.Released != nil:
		return fmt.Sprintf("owes@%d", line(body, v.Released.Released.Pos()))
	}
	return ""
}

// TestRegionOwes pins the debt a path carries out of the region (check.owe):
// on to the function's exits, past a labelled break or a goto, until a take
// again settles it, and only through its own function's graph: a function
// literal's statements are neither entered nor left.
func TestRegionOwes(t *testing.T) {
	tests := []struct{ name, body, want string }{
		{"past_the_end_of_an_if_to_a_return", "if x > 0 {\nx = 0\ndefer g()\ng()\n}\nreturn", "owes@7"},
		{"settled_by_a_take_again", "if x > 0 {\nx = 0\ndefer g()\ng()\n}\nx = 1\nreturn", ""},
		{"labelled_break_to_a_return", "l: for {\nx = 0\ndefer g()\nfor {\ng()\nbreak l\n}\n}\nreturn", "owes@8"},
		{"labelled_break_over_a_take_again", "l: for {\nx = 0\ndefer g()\nfor {\ng()\nbreak l\n}\nx = 1\n}\nreturn", "owes@8"},
		{"goto_out_of_the_region", "{\nx = 0\ndefer g()\ng()\ngoto out\n}\nx++\nout:\nreturn", "owes@7"},
		{"goto_over_a_take_again", "{\nx = 0\ndefer g()\ng()\ngoto out\n}\nx = 1\nout:\nreturn", "owes@7"},
		{"goto_to_a_take_again", "{\nx = 0\ndefer g()\ng()\ngoto in\n}\nreturn\nin:\nx = 1\nreturn", ""},
		{"settled_and_held_back_at_the_take", "for {\n{\nx = 0\ndefer g()\ng()\n}\nx = 1\n}", "held"},
		// A return in a literal is no exit of f, and a take again in one
		// does not settle f's debt.
		{"return_in_a_literal", "if x > 0 {\nx = 0\ndefer g()\ng()\n}\nfunc() { return }()\nx = 1\nreturn", ""},
		{"take_again_in_a_literal", "if x > 0 {\nx = 0\ndefer g()\ng()\n}\nfunc() { x = 1 }()\nreturn", "owes@7"},
		// In a literal, the debt reaches the literal's return, not f's
		// statements after it.
		{"out_of_a_literal", "func() {\nif x > 0 {\nx = 0\ndefer g()\ng()\n}\n}()\nx = 1\nreturn", "owes@8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := owes(t, tt.body); got != tt.want {
				t.Errorf("Held(%q) = %q, want %q", tt.body, got, tt.want)
			}
		})
	}
}

// TestRegionNamesForwardGoto pins that a path that took a forward goto to a
// label inside the region is reported at that goto.
func TestRegionNamesForwardGoto(t *testing.T) {
	tests := []struct{ body, want string }{
		{"x = 0\nif x > 0 {\ngoto out\n}\ng()\nout:\nreturn", "goto@6"},
		{"x = 0\nif x > 0 {\ngoto out\n}\nx++\nout:\ng()", ""},
		{"x = 0\nif x > 0 {\ngoto out\n}\nreturn\nout:\ng()", "return@8"},
	}
	for _, tt := range tests {
		if got := held(t, tt.body, -1); got != tt.want {
			t.Errorf("Held(%q) = %q, want %q", tt.body, got, tt.want)
		}
	}
}

// TestRegionChecked pins Region.Checked: no path follows its true edge,
// and the plain advice goes after it.
func TestRegionChecked(t *testing.T) {
	tests := []struct {
		name, body, want string
		checked          int
	}{
		{"true_edge_not_followed", "x = 0; if x != 0 { return }; g()", "", 0},
		{"true_edge_followed", "x = 0; if x != 0 { return }; g()", "return@4", -1},
		{"advice_after_the_check", "for { x = 0; if x != 0 { continue }; defer g(); return }", "", 0},
		{"advice_right_after_the_take", "for { x = 0; if x != 0 { continue }; defer g(); return }", "continue@4+loop", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := held(t, tt.body, tt.checked); got != tt.want {
				t.Errorf("Held(%q) = %q, want %q", tt.body, got, tt.want)
			}
		})
	}
}

// TestReaching pins the facts that reach a node from the function's entry.
func TestReaching(t *testing.T) {
	tests := []struct {
		body string
		want string // the facts' Deferred, by line, or - for none
	}{
		{"x = 0", "-"},
		{"defer g()\nx = 0", "4"},
		{"if x > 0 {\ndefer g()\n}\nx = 0", "- 5"},
		{"g()\nx = 0", ""},                                   // the path ends at g()
		{"if x > 0 {\ndefer g()\n(panic(x))\n}\nx = 0", "-"}, // a parenthesised panic ends its path
	}
	for _, tt := range tests {
		_, block, info := parseBody(t, tt.body)
		var taken ast.Node
		ast.Inspect(block, func(n ast.Node) bool {
			if a, ok := n.(*ast.AssignStmt); ok {
				taken = a
			}
			return taken == nil
		})
		facts := newGraph(info, block).Reaching(taken, func(n ast.Node, f Fact) (Fact, bool) {
			if es, ok := n.(*ast.ExprStmt); ok && isG(es.X) {
				return f, false
			}
			return testTransfer(n, f)
		})
		var got []string
		for _, f := range facts {
			if f.Deferred == nil {
				got = append(got, "-")
			} else {
				got = append(got, strconv.Itoa(line(tt.body, f.Deferred.Pos())))
			}
		}
		slices.Sort(got)
		if strings.Join(got, " ") != tt.want {
			t.Errorf("Reaching(%q) = %q, want %q", tt.body, strings.Join(got, " "), tt.want)
		}
	}
}

// TestRegionChainedGotos bounds the dataflow over a chain of forward gotos,
// each to the next label: the facts grow with the gotos (Fact.via), and the
// check must stay fast.
func TestRegionChainedGotos(t *testing.T) {
	var body strings.Builder
	body.WriteString("x = 0\n")
	for i := range 30 {
		fmt.Fprintf(&body, "if x > %d { goto l%d }\nl%d:\n", i, i, i)
	}
	body.WriteString("g()")
	g, r := prepare(t, body.String(), -1)
	done := make(chan Verdict, 1)
	go func() { done <- g.Held(r) }() // the time bound fails the test without waiting
	select {
	case v := <-done:
		if v.Held {
			t.Errorf("Held over 30 chained gotos = %+v, want released by g() at the end", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Held over 30 chained gotos took more than 2s")
	}
}

// TestGraphsOf pins Graphs.Of: one graph per function body, built once; a
// function literal has its own.
func TestGraphsOf(t *testing.T) {
	file, body, info := parseBody(t, "x++; func() { x-- }()")
	inc := body.List[0]
	var dec ast.Node
	ast.Inspect(body.List[1], func(n ast.Node) bool {
		if s, ok := n.(*ast.IncDecStmt); ok {
			dec = s
		}
		return dec == nil
	})
	gs := NewGraphs(info)
	f, lit := gs.Of(file, inc), gs.Of(file, dec)
	if f != gs.Of(file, body.List[1]) || f == lit || lit != gs.Of(file, dec) {
		t.Errorf("Of: f's statements share a graph = %v, the literal has its own = %v, built once = %v",
			f == gs.Of(file, body.List[1]), f != lit, lit == gs.Of(file, dec))
	}
	if _, ok := lit.nodes[dec]; !ok {
		t.Error("Of(x--) is not the literal's graph")
	}
}

// parseBody type-checks func f(x int) { body } and returns its file, body and
// type info.
func parseBody(t *testing.T, body string) (*ast.File, *ast.BlockStmt, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", "package p\nfunc g() {}\nfunc f(x int) {\n"+body+"\n}\n", 0)
	if err != nil {
		t.Fatalf("ParseFile(%q): %v", body, err)
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
	if _, err := new(types.Config).Check("p", fset, []*ast.File{file}, info); err != nil {
		t.Fatalf("Check(%q): %v", body, err)
	}
	fn, ok := file.Decls[1].(*ast.FuncDecl)
	if !ok {
		t.Fatalf("Decls[1] is %T, want *ast.FuncDecl", file.Decls[1])
	}
	return file, fn.Body, info
}
