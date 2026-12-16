package stmtident

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/cfg"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Graphs builds the Graph of each function body once, on first use; a rule
// keeps one per pass.
type Graphs struct {
	info   *types.Info
	bodies map[*ast.File][]*ast.BlockStmt // each file's function bodies, outer before inner
	built  map[*ast.BlockStmt]*Graph
}

// NewGraphs returns an empty Graphs over info.
func NewGraphs(info *types.Info) *Graphs {
	return &Graphs{info: info, bodies: map[*ast.File][]*ast.BlockStmt{}, built: map[*ast.BlockStmt]*Graph{}}
}

// Of returns the Graph of the innermost function declaration or literal
// around n in file.
func (gs *Graphs) Of(file *ast.File, n ast.Node) *Graph {
	bodies, ok := gs.bodies[file]
	if !ok {
		ast.Inspect(file, func(m ast.Node) bool {
			switch m := m.(type) {
			case *ast.FuncDecl:
				if m.Body != nil {
					bodies = append(bodies, m.Body)
				}
			case *ast.FuncLit:
				bodies = append(bodies, m.Body)
			}
			return true
		})
		gs.bodies[file] = bodies
	}
	var body *ast.BlockStmt
	for _, b := range slices.Backward(bodies) {
		if b.Pos() <= n.Pos() && n.End() <= b.End() {
			body = b
			break
		}
	}
	g, ok := gs.built[body]
	if !ok {
		g = newGraph(gs.info, body)
		gs.built[body] = g
	}
	return g
}

// Graph is a function body's control-flow graph, built by
// golang.org/x/tools/go/cfg with the calls that never return (Never), and
// the jump statement that ends each block: go/cfg makes a jump an edge from
// the block current at it, not a node.
type Graph struct {
	blocks []*cfg.Block            // Blocks[0] is the entry
	kinds  map[blockKey]*cfg.Block // the last block of each kind and statement
	nodes  map[ast.Node]place
	preds  map[*cfg.Block][]*cfg.Block
	jumps  map[*cfg.Block]*ast.BranchStmt
	exits  map[ast.Node]exit   // the nodes holding an exit (exitKind)
	cuts   map[ast.Node]bool   // the expression statements calling a function that never returns
	noPath map[*cfg.Block]bool // the dead end after the last case of a select with no default
}

type blockKey struct {
	kind cfg.BlockKind
	stmt ast.Stmt
}

// place is a node's block and index in it.
type place struct {
	b *cfg.Block
	i int
}

type exit struct {
	pos  token.Pos
	kind string
}

func newGraph(info *types.Info, body *ast.BlockStmt) *Graph {
	c := cfg.New(body, func(call *ast.CallExpr) bool { return !Never(info, call) })
	g := &Graph{blocks: c.Blocks, kinds: map[blockKey]*cfg.Block{}, nodes: map[ast.Node]place{},
		preds: map[*cfg.Block][]*cfg.Block{}, jumps: map[*cfg.Block]*ast.BranchStmt{}, exits: map[ast.Node]exit{}, cuts: map[ast.Node]bool{},
		noPath: map[*cfg.Block]bool{}}
	for _, b := range c.Blocks {
		g.kinds[blockKey{b.Kind, b.Stmt}] = b
		for _, s := range b.Succs {
			g.preds[s] = append(g.preds[s], b)
		}
		for i, n := range b.Nodes {
			g.nodes[n] = place{b, i}
			if e, ok := exitIn(info, n); ok {
				g.exits[n] = e
			}
			// go/cfg asks mayReturn only for an unparenthesised call
			// (builder.go), so (panic(x)) does not end its block.
			if es, ok := n.(*ast.ExprStmt); ok {
				if call, ok := ast.Unparen(es.X).(*ast.CallExpr); ok && Never(info, call) {
					g.cuts[n] = true
				}
			}
		}
	}
	g.list(body.List, c.Blocks[0])
	return g
}

// Never reports whether call never returns: panic, runtime.Goexit, a test
// stop that always stops (testident.AlwaysStops) or a process exit
// (ProcessExit).
func Never(info *types.Info, call *ast.CallExpr) bool {
	return objident.Builtin(info, call, "panic") || objident.PkgFunc(info, call, "runtime") == "Goexit" ||
		testident.AlwaysStops(info, call) || ProcessExit(info, call)
}

// exitIn returns the first exit (exitKind) in n, outside function literals.
func exitIn(info *types.Info, n ast.Node) (exit, bool) {
	var e exit
	ast.Inspect(n, func(m ast.Node) bool {
		if _, lit := m.(*ast.FuncLit); lit || e.kind != "" {
			return false
		}
		if kind, ok := exitKind(info, m); ok {
			e = exit{m.Pos(), kind}
		}
		return true
	})
	return e, e.kind != ""
}

func (g *Graph) block(kind cfg.BlockKind, stmt ast.Stmt) *cfg.Block {
	return g.kinds[blockKey{kind, stmt}]
}

// list records the block each jump in list ends, as go/cfg's builder makes
// it from cur, the block current before list, and returns the block current
// after list.
func (g *Graph) list(list []ast.Stmt, cur *cfg.Block) *cfg.Block {
	for _, s := range list {
		cur = g.stmt(s, cur)
	}
	return cur
}

func (g *Graph) stmt(s ast.Stmt, cur *cfg.Block) *cfg.Block {
	switch s := s.(type) {
	case *ast.LabeledStmt:
		return g.stmt(s.Stmt, g.block(cfg.KindLabel, s))
	case *ast.BranchStmt:
		g.jumps[cur] = s
		return g.block(cfg.KindUnreachable, s)
	case *ast.ReturnStmt, *ast.ExprStmt:
		if u := g.block(cfg.KindUnreachable, s); u != nil {
			return u
		}
	case *ast.BlockStmt:
		return g.list(s.List, cur)
	case *ast.IfStmt:
		g.list(s.Body.List, g.block(cfg.KindIfThen, s))
		if s.Else != nil {
			g.stmt(s.Else, g.block(cfg.KindIfElse, s))
		}
		return g.block(cfg.KindIfDone, s)
	case *ast.ForStmt:
		g.list(s.Body.List, g.block(cfg.KindForBody, s))
		return g.block(cfg.KindForDone, s)
	case *ast.RangeStmt:
		g.list(s.Body.List, g.block(cfg.KindRangeBody, s))
		return g.block(cfg.KindRangeDone, s)
	case *ast.SwitchStmt:
		for _, c := range s.Body.List {
			list, _ := Body(c)
			g.list(list, g.block(cfg.KindSwitchCaseBody, c))
		}
		return g.block(cfg.KindSwitchDone, s)
	case *ast.TypeSwitchStmt:
		g.clauses(s.Body, cur, cfg.KindSwitchCaseBody, cfg.KindSwitchNextCase)
		return g.block(cfg.KindSwitchDone, s)
	case *ast.SelectStmt:
		g.clauses(s.Body, cur, cfg.KindSelectCaseBody, cfg.KindSelectAfterCase)
		return g.block(cfg.KindSelectDone, s)
	}
	return cur
}

// clauses walks the clauses of a type switch or select. go/cfg gives the
// default clause no block of its own: it runs in the block after the last
// other clause's case, or in cur when there is none (builder.go,
// typeSwitchStmt and selectStmt).
func (g *Graph) clauses(body *ast.BlockStmt, cur *cfg.Block, bodyKind, nextKind cfg.BlockKind) {
	var dflt []ast.Stmt
	for _, c := range body.List {
		list, _ := Body(c)
		if isDefault(c) {
			dflt = list
			continue
		}
		g.list(list, g.block(bodyKind, c))
		cur = g.block(nextKind, c)
	}
	if nextKind == cfg.KindSelectAfterCase && len(body.List) > 0 && !slices.ContainsFunc(body.List, isDefault) {
		g.noPath[cur] = true // a select with no default waits: no path goes on after its last case
	}
	g.list(dflt, cur)
}

// isDefault reports whether c, a case or select clause, is the default.
func isDefault(c ast.Stmt) bool {
	switch c := c.(type) {
	case *ast.CaseClause:
		return c.List == nil
	case *ast.CommClause:
		return c.Comm == nil
	}
	return false
}

// Fact is what one path knows of a resource at a point of its function.
type Fact struct {
	Open bool // the resource is held
	// Retake marks a deferred take registered after Deferred: it runs
	// first (last in, first out), so a release no longer leaves Deferred
	// releasing a resource not held.
	Retake   bool
	Deferred ast.Node // the first deferred release the path registered, or nil
	// Released is a release run while Deferred was pending, the resource
	// not taken again since, or nil: the deferred release would release a
	// resource not held.
	Released ast.Node
	via      *ast.BranchStmt // the first forward goto the path took to a label in the region
}

// Transfer returns f after n, a node of the graph (a statement, an
// expression or a ValueSpec); false ends the path there.
type Transfer func(n ast.Node, f Fact) (Fact, bool)

// Region is the check of a resource that the node Taken takes: its paths
// start after Taken with the facts Start and run through Rest, the
// statements after Taken in its list (function literals excluded: they have
// their own graph), until they leave it.
type Region struct {
	Taken    ast.Node
	Rest     []ast.Stmt
	Start    []Fact
	Transfer Transfer
	// Checked is nil or a check of Taken's outcome in Rest (if err != nil,
	// require.NoError(t, err)): no path follows an if's true edge, its calls
	// are no exits, and the plain advice puts the deferred release after it.
	Checked ast.Stmt
}

// Verdict is Held's answer.
type Verdict struct {
	Held bool      // the resource is still held at an exit or at the region's end
	Pos  token.Pos // the exit, or token.NoPos for the region's end
	Kind string    // the exit: return, break, continue, goto, or the call Exit names
	Loop bool      // Taken runs again from where the plain advice defers the release
	// Parked marks the region's end reported because a path holds the
	// resource for good: it never returns, so no deferred release runs.
	Parked bool
	// Released is, of the facts with a Released at a function exit or on a
	// path back to Taken, the one with the first Released, or the zero Fact.
	Released Fact
}

type point struct {
	b *cfg.Block
	f Fact
}

// Held returns the first exit of r, in source order with the region's end
// last, on a path where the resource is still held:
//   - a function exit (a return or a call Exit names) where no release is
//     deferred: a deferred release runs there;
//   - a jump out of the region (break, continue, goto), or its end (falling
//     out of it, a fallthrough, a path back to Taken), where no release is
//     deferred, or one is but Taken can run again before it does, so the
//     next take finds the resource held;
//   - the region's end, when no exit is reported and a path holds the
//     resource for good: it reaches a block from which no path releases it,
//     defers its release or ends the process, also when another path
//     releases it. A path that ends the process holds nothing for good.
//     Verdict.Parked tells this report from the others: that path never
//     returns, so a deferred release would not run there either.
//
// A path that took a forward goto to a label in the region is reported at
// that goto. A call that never returns (Never) ends its path, also in
// parentheses.
func (g *Graph) Held(r Region) Verdict {
	c := check{g: g, r: r, at: g.nodes[r.Taken], again: g.reaches(g.nodes[r.Taken]), seen: map[point]bool{},
		freed: map[*cfg.Block]bool{}, stuck: map[*cfg.Block]bool{}}
	if s, ok := r.Checked.(*ast.IfStmt); ok {
		c.cond = s.Cond
	}
	for _, f := range r.Start {
		c.visit(c.at.b, c.at.i+1, f)
	}
	for len(c.work) > 0 {
		p := c.work[len(c.work)-1]
		c.work = c.work[:len(c.work)-1]
		c.visit(p.b, 0, p.f)
	}
	if !c.first.Held && c.parked() {
		c.first.Held, c.first.Parked = true, true
	}
	c.first.Loop, c.first.Released = c.loop(), c.released
	return c.first
}

// check is one Held call.
type check struct {
	g        *Graph
	r        Region
	at       place
	cond     ast.Expr // the check's condition, whose true edge no path follows
	again    func(*cfg.Block, int) bool
	first    Verdict
	released Fact // Verdict.Released
	seen     map[point]bool
	owed     map[point]bool // the points owe has queued, nil until it runs
	// freed holds the blocks in which a held fact, open with no deferred
	// release, is released, deferred or ended (also by a process exit),
	// even if a Lock that restores it follows; stuck those it leaves held.
	freed, stuck map[*cfg.Block]bool
	work         []point
}

func (c *check) in(n ast.Node) bool {
	rest := c.r.Rest
	return len(rest) > 0 && rest[0].Pos() <= n.Pos() && n.End() <= rest[len(rest)-1].End()
}

func (c *check) member(b *cfg.Block) bool {
	return b != c.at.b && b.Stmt != nil && c.in(b.Stmt)
}

// follows reports whether a path follows b's i-th edge.
func (c *check) follows(b *cfg.Block, i int) bool {
	return i != 0 || c.cond == nil || len(b.Nodes) == 0 || b.Nodes[len(b.Nodes)-1] != c.cond
}

func (c *check) report(f Fact, pos token.Pos, kind string) {
	if f.via != nil {
		pos, kind = f.via.Pos(), "goto"
	}
	if !c.first.Held || pos != token.NoPos && (c.first.Pos == token.NoPos || pos < c.first.Pos) {
		c.first = Verdict{Held: true, Pos: pos, Kind: kind}
	}
}

// release records f, at a function exit or on a path back to Taken, when it
// has the first Released.
func (c *check) release(f Fact) {
	if f.Released != nil && (c.released.Released == nil || f.Released.Pos() < c.released.Released.Pos()) {
		c.released = f
	}
}

// visit runs f through b from its from-th node, then along b's edges.
func (c *check) visit(b *cfg.Block, from int, f Fact) {
	f, ok := c.through(b, from, f)
	if !ok {
		return
	}
	if f.Open && f.Deferred == nil {
		c.stuck[b] = true
	}
	for i, t := range b.Succs {
		if c.follows(b, i) {
			c.leave(b, t, f)
		}
	}
}

// through runs f through b's nodes from the from-th; false when its path
// ends in b: at the region's end, a call that never returns or by Transfer.
func (c *check) through(b *cfg.Block, from int, f Fact) (Fact, bool) {
	for j := from; j < len(b.Nodes); j++ {
		n := b.Nodes[j]
		if !c.in(n) {
			if f.Open && (f.Deferred == nil || c.again(b, j)) {
				c.report(f, token.NoPos, "")
			}
			c.owe(b, j, f)
			return f, false
		}
		var ok bool
		if f, ok = c.step(b, n, f); !ok {
			return f, false
		}
		if e, ok := c.g.exits[n]; ok {
			if holds(f) && n != ast.Node(c.r.Checked) {
				c.report(f, e.pos, e.kind)
			}
			c.release(f)
		}
		if c.g.cuts[n] {
			if holds(f) {
				c.freed[b] = true // the process ends: nothing held for good
			}
			return f, false
		}
	}
	return f, true
}

// step runs f through n by the rule's transfer, and marks b freed when a
// held fact is released, deferred or ended there.
func (c *check) step(b *cfg.Block, n ast.Node, f Fact) (Fact, bool) {
	was := holds(f)
	f, ok := c.r.Transfer(n, f)
	if was && (!ok || !holds(f)) {
		c.freed[b] = true
	}
	return f, ok
}

// holds reports whether f holds the resource with no deferred release.
func holds(f Fact) bool {
	return f.Open && f.Deferred == nil
}

// leave moves f along the edge from b to t: into t when it is in the
// region, else out of it.
func (c *check) leave(b, t *cfg.Block, f Fact) {
	br := c.g.jumps[b]
	if !c.member(t) {
		c.owe(t, 0, f)
	}
	switch {
	case c.member(t):
		if f.via == nil && br != nil && br.Tok == token.GOTO && t.Stmt.Pos() > br.Pos() {
			f.via = br
		}
		if p := (point{t, f}); !c.seen[p] {
			c.seen[p] = true
			c.work = append(c.work, p)
		}
	case !f.Open || f.Deferred != nil && !c.again(t, 0):
	case br != nil && br.Tok != token.FALLTHROUGH:
		c.report(f, br.Pos(), br.Tok.String())
	default:
		c.report(f, token.NoPos, "")
	}
}

// owe follows f, leaving the region at b's from-th node, through the rest
// of the function while it owes a deferred release (Released): a deferred
// call runs when the function returns, whichever block registered it (Go
// spec, Defer statements). A function exit records it (release), also
// falling off the function's end, and so does a path back to Taken, which
// registers the deferred release again. Transfer settles it (a take again)
// or ends the path, and so does a call that never returns. Settled, the
// path runs on: back at Taken, which then finds the resource held, it is
// reported at the region's end.
func (c *check) owe(b *cfg.Block, from int, f Fact) {
	if f.Released == nil {
		return
	}
	if c.owed == nil {
		c.owed = map[point]bool{}
	}
	var work []point
	for {
		var ok bool
		if f, ok = c.outside(b, from, f); ok && (f.Released != nil || f.Open) {
			for _, t := range b.Succs {
				if p := (point{t, f}); !c.owed[p] {
					c.owed[p] = true
					work = append(work, p)
				}
			}
		}
		if len(work) == 0 {
			return
		}
		b, from, f = work[len(work)-1].b, 0, work[len(work)-1].f
		work = work[:len(work)-1]
	}
}

// outside runs f, a path owe follows, through b's nodes from the from-th;
// false when its path ends in b.
func (c *check) outside(b *cfg.Block, from int, f Fact) (Fact, bool) {
	for _, n := range b.Nodes[from:] {
		if n == c.r.Taken {
			if f.Released != nil {
				c.release(f)
			} else if f.Open {
				c.report(f, token.NoPos, "")
			}
			return f, false
		}
		var ok bool
		if f, ok = c.r.Transfer(n, f); !ok {
			return f, false
		}
		if _, exit := c.g.exits[n]; exit {
			c.release(f)
			return f, false
		}
		if c.g.cuts[n] {
			return f, false
		}
	}
	return f, true
}

// parked reports whether a path holds the resource for good: a block it
// leaves still held from which no path releases it, defers its release or
// ends the process, or that it leaves held with nowhere to go (select {}
// after a release and a restoring Lock in the same block), whatever other
// paths do. The dead end after the last case of a select with no default
// is no path.
func (c *check) parked() bool {
	ends := maps.Clone(c.freed) // the blocks from which a path stops holding it
	work := slices.Collect(maps.Keys(c.freed))
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		for _, p := range c.g.preds[b] {
			if c.stuck[p] && !ends[p] {
				ends[p] = true
				work = append(work, p)
			}
		}
	}
	for b := range c.stuck {
		if !c.g.noPath[b] && (!ends[b] || len(b.Succs) == 0) {
			return true
		}
	}
	return false
}

// loop reports whether Taken runs again from where the plain advice defers
// the release: on an if Checked's false edge, or right after Taken (a
// checking call between ends the path only where nothing after it runs).
func (c *check) loop() bool {
	if s, ok := c.r.Checked.(*ast.IfStmt); ok {
		return c.again(c.g.nodes[s.Cond].b.Succs[1], 0)
	}
	return c.again(c.at.b, c.at.i+1)
}

// reaches returns whether a path from a point, a block and the index of a
// node in it, runs to again, not passing a call that never returns.
func (g *Graph) reaches(to place) func(b *cfg.Block, from int) bool {
	cut := func(b *cfg.Block, from, until int) bool {
		return slices.ContainsFunc(b.Nodes[from:until], func(n ast.Node) bool { return g.cuts[n] })
	}
	enters := map[*cfg.Block]bool{} // entering the block at its start reaches to
	var work []*cfg.Block
	if !cut(to.b, 0, to.i) {
		enters[to.b] = true
		work = append(work, to.b)
	}
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		for _, p := range g.preds[b] {
			if !enters[p] && !cut(p, 0, len(p.Nodes)) {
				enters[p] = true
				work = append(work, p)
			}
		}
	}
	return func(b *cfg.Block, from int) bool {
		if b == to.b && from <= to.i {
			return !cut(b, from, to.i)
		}
		return !cut(b, from, len(b.Nodes)) && slices.ContainsFunc(b.Succs, func(s *cfg.Block) bool { return enters[s] })
	}
}

// Reaching returns the facts that reach n from the function's entry, every
// path starting from the zero Fact and running through each node, n
// included, by transfer. A call that never returns ends its path.
func (g *Graph) Reaching(n ast.Node, transfer Transfer) []Fact {
	at := g.nodes[n]
	var out []Fact
	start := point{g.blocks[0], Fact{}}
	seen := map[point]bool{start: true}
	work := []point{start}
	for len(work) > 0 {
		p := work[len(work)-1]
		work = work[:len(work)-1]
		f, alive := p.f, true
		for i, m := range p.b.Nodes {
			if p.b == at.b && i == at.i && !slices.Contains(out, f) {
				out = append(out, f)
			}
			if f, alive = transfer(m, f); !alive || g.cuts[m] {
				alive = false
				break
			}
		}
		for _, t := range p.b.Succs {
			if q := (point{t, f}); alive && !seen[q] {
				seen[q] = true
				work = append(work, q)
			}
		}
	}
	return out
}
