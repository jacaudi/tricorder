package modcheck

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Module is the main module as the rules see it: every package with its test
// variants, type-checked from source, plus the facts more than one rule needs.
// Rules read it and never change it.
type Module struct {
	// Path is the main module's path.
	Path string
	// Root is the directory holding the main module's go.mod.
	Root string
	// WorkDir is the directory Load was given; text and JSON paths are
	// relative to it.
	WorkDir string
	// Fset holds every position. Printed positions are Fset.Position, which
	// applies //line directives; keys (Key) are not adjusted.
	Fset *token.FileSet
	// Pkgs are the analysed packages, all variants: the main module's initial
	// packages minus the generated test mains, ordered by ID, so a package
	// precedes its test variants.
	Pkgs []*packages.Package

	plain     map[string]*packages.Package // by package path
	generated map[string]bool              // file name -> generated, over every variant
	genLines  map[string]bool              // adjusted file:line of every line of a generated file
	defs      []definition
	cands     []candidate                  // implementation candidates, in Defs order
	refs      map[string]map[string]string // declaration key -> use-site key -> package path
	closures  map[*types.Package]map[string]*types.Package
	rules     []Rule
	disabled  map[string]bool
	src       map[string][]byte // file contents, read on demand
}

// notInModule is the failure for a directory outside any module.
const notInModule = "not inside a Go module"

// Load type-checks the whole main module that contains dir, test variants
// included (D235): every package under the module root, built with the given
// build tags. Any package or type error fails the load; the error carries
// each one as path:line:col: message.
func Load(ctx context.Context, dir string, tags []string) (*Module, error) {
	workDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", dir, err)
	}
	gomod, err := goMod(ctx, workDir)
	if err != nil {
		return nil, err
	}
	root := filepath.Dir(gomod)

	cfg := &packages.Config{
		Context: ctx,
		Dir:     root,
		Fset:    token.NewFileSet(),
		Tests:   true,
		Mode:    packages.LoadAllSyntax | packages.NeedModule,
	}
	if len(tags) > 0 {
		cfg.BuildFlags = []string{"-tags=" + strings.Join(tags, ",")}
	}
	pkgs, err := packages.Load(cfg, filepath.Join(root, "..."))
	if err != nil {
		return nil, fmt.Errorf("load packages in %s: %w", root, err)
	}
	if err := loadErrors(pkgs); err != nil {
		return nil, err
	}

	m := &Module{Root: root, WorkDir: workDir, Fset: cfg.Fset}
	for _, p := range pkgs {
		// A generated test main (ID ending .test) is in the main module too.
		if p.Module == nil || p.Module.GoMod != gomod || strings.HasSuffix(p.ID, ".test") {
			continue
		}
		m.Path = p.Module.Path
		m.Pkgs = append(m.Pkgs, p)
	}
	// A module with no package to check would pass every rule and exit 0.
	if len(m.Pkgs) == 0 {
		return nil, fmt.Errorf("no packages of module %s matched; run it in a module that has Go packages", gomod)
	}
	slices.SortFunc(m.Pkgs, func(a, b *packages.Package) int { return strings.Compare(a.ID, b.ID) })
	m.index()
	return m, nil
}

// goMod returns the go.mod file of the module containing dir, as go env GOMOD
// names it (in workspace mode too: the module of dir, not the workspace).
func goMod(ctx context.Context, dir string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", "env", "GOMOD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			return "", fmt.Errorf("go env GOMOD in %s: %s: %w", dir, strings.TrimSpace(string(exit.Stderr)), err)
		}
		return "", fmt.Errorf("go env GOMOD in %s: %w", dir, err)
	}
	gomod := strings.TrimSpace(string(out))
	if gomod == "" || gomod == os.DevNull {
		return "", errors.New(notInModule)
	}
	return gomod, nil
}

// loadErrors returns every error of every loaded package as one error, one
// path:line:col: message line each, sorted and without duplicates (a package
// and its test variant report the same error), or nil.
func loadErrors(pkgs []*packages.Package) error {
	var lines []string
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			line := e.Msg
			if e.Pos != "" && e.Pos != "-" {
				line = e.Pos + ": " + e.Msg
			}
			lines = append(lines, line)
		}
	})
	slices.Sort(lines)
	lines = slices.Compact(lines)
	errs := make([]error, len(lines))
	for i, line := range lines {
		errs[i] = errors.New(line)
	}
	return errors.Join(errs...)
}

// variant reports whether p is a test variant ("p [p.test]") or an external
// test package ("p_test [p.test]") rather than the plain package.
func variant(p *packages.Package) bool { return p.ID != p.PkgPath }

// index builds the lookups the helpers share.
func (m *Module) index() {
	m.plain = map[string]*packages.Package{}
	m.generated = map[string]bool{}
	m.closures = map[*types.Package]map[string]*types.Package{}
	m.src = map[string][]byte{}
	m.genLines = map[string]bool{}
	for _, p := range m.Pkgs {
		if !variant(p) {
			m.plain[p.PkgPath] = p
		}
		for _, f := range p.Syntax {
			name := m.Fset.File(f.FileStart).Name()
			if _, ok := m.generated[name]; !ok {
				m.generated[name] = ast.IsGenerated(f)
				if m.generated[name] {
					m.indexGeneratedLines(f)
				}
			}
		}
	}
	m.defs = m.collectDefs()
	m.indexFacts()
}
