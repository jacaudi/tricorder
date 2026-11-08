package recvname

import (
	"go/ast"
	"go/token"
	"go/types"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/nameident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a receiver named me and a receiver that does not abbreviate its type.
var Analyzer = &analysis.Analyzer{
	Name: "recvname",
	Doc: `reports a receiver named me and a one or two letter receiver that does not abbreviate its type

A receiver named me → one diagnostic at the name, asking for a one or two letter
abbreviation of the type: me names no type.

A receiver of one or two letters whose first letter, ignoring case, is not the
first letter of any word of the receiver's base type name (nameident.Words, so
ServerRunner has the words Server and Runner, and sr and rs both abbreviate it)
→ one diagnostic at the name. The base type name is the one written in the
receiver, without the pointer, parentheses and type arguments; for an alias it
is the alias's name or the name of the type it stands for. A receiver
reported for being me is not reported again. An alias chain is followed
only to its end (type Top = Mid; type Mid = Widget counts Top and Widget, not
Mid), and a generic Write(p T) with T constrained to ~[]byte is not a writer.

A receiver w is not reported when the type's pointer method set has a
Write([]byte) (int, error) method, which io.Writer and http.ResponseWriter both
require, and a receiver r is not reported when it has a
Read([]byte) (int, error) method (io.Reader), as the code review comments and
Google style bless those names. Blank and unnamed receivers and names of three
or more letters are revive receiver-naming's. Test files are checked too;
generated files are not.

Known false positive (D153): a role letter instead of the type's, as h for a
handler type or f for a fake; suppress with //nolint:tricorder // recvname: <why>.

(Go code review comments: receiver names; Google style: receiver names)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-recvname",
	Run: run,
}

// maxLen is the longest receiver name, in letters, the abbreviation clause judges.
const maxLen = 2

// ioSig returns the signature of io.Writer's Write and io.Reader's Read.
func ioSig() *types.Signature {
	return types.NewSignatureType(nil, nil, nil,
		types.NewTuple(types.NewVar(token.NoPos, nil, "p", types.NewSlice(types.Typ[types.Byte]))),
		types.NewTuple(
			types.NewVar(token.NoPos, nil, "n", types.Typ[types.Int]),
			types.NewVar(token.NoPos, nil, "err", types.Universe.Lookup("error").Type()),
		), false)
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv != nil {
				for _, field := range fn.Recv.List {
					check(pass, field)
				}
			}
		}
	}
	return nil, nil
}

// check reports the receiver field's name for the clause it breaks.
func check(pass *analysis.Pass, field *ast.Field) {
	if len(field.Names) == 0 || field.Names[0].Name == "_" {
		return
	}
	id := field.Names[0]
	base := baseName(field.Type)
	if id.Name == "me" {
		pass.Reportf(id.Pos(), "receiver name me is generic; use a one or two letter abbreviation of %s (Go code review comments: receiver names)", base)
		return
	}
	if utf8.RuneCountInString(id.Name) > maxLen {
		return
	}
	t, standsFor := namedType(pass.TypesInfo.Defs[id].Type())
	if abbreviates(id.Name, base, standsFor) || blessed(id.Name, t) {
		return
	}
	pass.Reportf(id.Pos(), "receiver %s does not abbreviate %s; use a one or two letter abbreviation of the type (Google style: receiver names)", id.Name, base)
}

// baseName returns the type name written in the receiver type expression e,
// without pointer, parentheses and type arguments. A type-checked receiver is
// always one of these forms.
func baseName(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.ParenExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.IndexListExpr:
			e = x.X
		case *ast.Ident:
			return x.Name
		default:
			return ""
		}
	}
}

// namedType returns the defined type a receiver of type t, T or *T, belongs to,
// and the name of that type when t is spelled through an alias, else "". An
// alias may stand for a pointer (type P = *T), which is stripped too.
func namedType(t types.Type) (types.Type, string) {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	alias, ok := t.(*types.Alias)
	if !ok {
		return t, ""
	}
	t = types.Unalias(alias)
	if ptr, ok := t.(*types.Pointer); ok { // type P = *T
		t = types.Unalias(ptr.Elem())
	}
	if named, ok := t.(*types.Named); ok {
		return t, named.Obj().Name()
	}
	return t, ""
}

// abbreviates reports whether the first letter of name, ignoring case, is the
// first letter of a word of any of the type names.
func abbreviates(name string, typeNames ...string) bool {
	first, _ := utf8.DecodeRuneInString(name)
	for _, typeName := range typeNames {
		for _, word := range nameident.Words(typeName) {
			if r, _ := utf8.DecodeRuneInString(word); unicode.ToLower(r) == unicode.ToLower(first) {
				return true
			}
		}
	}
	return false
}

// blessed reports whether name is w and the pointer method set of t has Write,
// or r and it has Read, each with io.Writer's and io.Reader's signature.
// http.ResponseWriter implies io.Writer, so Write covers both.
func blessed(name string, t types.Type) bool {
	var method string
	switch name {
	case "w":
		method = "Write"
	case "r":
		method = "Read"
	default:
		return false
	}
	// *T's method set holds every method of T, whichever receiver declares it.
	obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(t), false, nil, method)
	fn, ok := obj.(*types.Func)
	return ok && types.Identical(fn.Type(), ioSig())
}
