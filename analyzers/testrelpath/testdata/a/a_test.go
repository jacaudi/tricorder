package a

import (
	"io/ioutil"
	"os"
	"path"
	"path/filepath"
	"testing"
)

const outName = "const.txt"

type fileName string

const typedName fileName = "typed.txt"

type store struct{}

func (store) WriteFile(name string, data []byte, perm os.FileMode) error { return nil }

func (store) Create(name string) error { return nil }

func TestCheckedFunctions(t *testing.T) {
	_ = os.WriteFile("out.txt", nil, 0o644)                   // want `test writes to relative path "out\.txt"; use t\.TempDir\(\) \(go-standards §8\.1\)`
	_, _ = os.Create("create.txt")                            // want `test writes to relative path "create\.txt"`
	_ = os.Mkdir("dir", 0o755)                                // want `test writes to relative path "dir"`
	_ = os.MkdirAll("a/b", 0o755)                             // want `test writes to relative path "a/b"`
	_ = os.Remove("gone")                                     // want `test writes to relative path "gone"`
	_ = os.RemoveAll("tree")                                  // want `test writes to relative path "tree"`
	_ = os.Rename("old", "new")                               // want `test writes to relative path "old"` `test writes to relative path "new"`
	_ = os.Symlink("target", "link")                          // want `test writes to relative path "link"`
	_ = os.Rename(filepath.Join(t.TempDir(), "old"), "moved") // want `test writes to relative path "moved"`
	_ = os.Rename("taken", filepath.Join(t.TempDir(), "new")) // want `test writes to relative path "taken"`
}

func TestOpenFileFlags(t *testing.T) {
	_, _ = os.OpenFile("wronly", os.O_WRONLY, 0o644)               // want `test writes to relative path "wronly"`
	_, _ = os.OpenFile("rdwr", os.O_RDWR, 0o644)                   // want `test writes to relative path "rdwr"`
	_, _ = os.OpenFile("create", os.O_CREATE, 0o644)               // want `test writes to relative path "create"`
	_, _ = os.OpenFile("append", os.O_APPEND, 0o644)               // want `test writes to relative path "append"`
	_, _ = os.OpenFile("trunc", os.O_TRUNC, 0o644)                 // want `test writes to relative path "trunc"`
	_, _ = os.OpenFile("both", os.O_CREATE|os.O_EXCL|os.O_RDWR, 0) // want `test writes to relative path "both"`
	_, _ = os.OpenFile("read", os.O_RDONLY, 0)
	_, _ = os.OpenFile("excl", os.O_EXCL, 0)
	_, _ = os.OpenFile("sync", os.O_SYNC, 0)
	flag := os.O_CREATE
	_, _ = os.OpenFile("variable-flag", flag, 0o644)
	_, _ = os.OpenFile(triple())
}

func TestPathForms(t *testing.T) {
	_, _ = os.Create(outName)                                  // want `test writes to relative path "const\.txt"`
	_, _ = os.Create(string(typedName))                        // want `test writes to relative path "typed\.txt"`
	_, _ = os.Create(("paren.txt"))                            // want `test writes to relative path "paren\.txt"`
	_, _ = os.Create("con" + "cat.txt")                        // want `test writes to relative path "concat\.txt"`
	_, _ = os.Create("./dot.txt")                              // want `test writes to relative path "\./dot\.txt"`
	_ = os.RemoveAll(".")                                      // want `test writes to relative path "\."`
	_, _ = os.Create("../testdata/up.txt")                     // want `test writes to relative path "\.\./testdata/up\.txt"`
	_, _ = os.Create("testdata/../escaped.txt")                // want `test writes to relative path "testdata/\.\./escaped\.txt"`
	_, _ = os.Create("sub/testdata/x.txt")                     // want `test writes to relative path "sub/testdata/x\.txt"`
	_, _ = os.Create("testdatax")                              // want `test writes to relative path "testdatax"`
	_, _ = os.Create(filepath.Join("out", "joined.txt"))       // want `test writes to relative path "out/joined\.txt"`
	_, _ = os.Create(path.Join("out", "slash.txt"))            // want `test writes to relative path "out/slash\.txt"`
	_, _ = os.Create((filepath.Join("out", outName)))          // want `test writes to relative path "out/const\.txt"`
	_, _ = os.Create(filepath.Join("testdata", "..", "x.txt")) // want `test writes to relative path "x\.txt"`
	_ = os.WriteFile(
		"multi.txt", // want `test writes to relative path "multi\.txt"`
		nil,
		0o644,
	)
}

func TestNotRelativeWrites(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "x.txt"), nil, 0o644)
	_ = os.WriteFile(dir+"/x.txt", nil, 0o644)
	_ = os.WriteFile("out-"+name(), nil, 0o644)
	_ = os.WriteFile(filepath.Join("out", name()), nil, 0o644)
	_ = os.WriteFile(filepath.Join(filepath.Join("a", "b"), "c"), nil, 0o644)
	_ = os.WriteFile("/abs/out.txt", nil, 0o644)
	_ = os.WriteFile(filepath.Join("/abs", "out.txt"), nil, 0o644)
	_ = os.Symlink("relative-target", filepath.Join(dir, "link"))
	_ = os.Rename(pair())
	_, _ = os.Open("in.txt")
	_, _ = os.ReadFile("in.txt")
	_, _ = os.Stat("in.txt")
	_ = store{}.WriteFile("out.txt", nil, 0o644)
	_ = store{}.Create("out.txt")
	_ = Remove("same-name-in-this-package.txt")
	_ = os.WriteFile(Join("out", "x.txt"), nil, 0o644)
	_ = os.WriteFile(filepath.Clean("out/clean.txt"), nil, 0o644)
	_ = os.WriteFile(path.Base("out/base.txt"), nil, 0o644)
	_ = ioutil.WriteFile("ioutil.txt", nil, 0o644)
	create := os.Create
	_, _ = create("through-a-variable.txt")
}

func TestTestdataIsExempt(t *testing.T) {
	_ = os.MkdirAll("testdata", 0o755)
	_ = os.WriteFile("testdata/golden.txt", nil, 0o644)
	_ = os.WriteFile("./testdata/golden.txt", nil, 0o644)
	_ = os.WriteFile(filepath.Join("testdata", "golden.txt"), nil, 0o644)
	_ = os.WriteFile(path.Join("testdata", "sub", "golden.txt"), nil, 0o644)
}

func TestRootMethods(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, _ = root.Create("out.txt")
	_ = root.Mkdir("dir", 0o755)
	_ = root.Remove("gone")
	_, _ = root.OpenFile("log", os.O_CREATE, 0o644)
	_ = err.Error() // error's method belongs to no package
}

func TestChdir(t *testing.T) {
	t.Chdir(t.TempDir())
	_ = os.WriteFile("out.txt", nil, 0o644)
}

func TestChdirAfterTheWrite(t *testing.T) {
	_ = os.WriteFile("out.txt", nil, 0o644)
	t.Chdir(t.TempDir())
}

func TestChdirInALiteral(t *testing.T) {
	t.Run("sub", func(t *testing.T) { t.Chdir(t.TempDir()) })
	_ = os.WriteFile("out.txt", nil, 0o644)
}

func TestWriteInALiteral(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Run("sub", func(t *testing.T) {
		_ = os.WriteFile("out.txt", nil, 0o644)
	})
}

func BenchmarkChdir(b *testing.B) {
	b.Chdir(b.TempDir())
	_ = os.WriteFile("out.txt", nil, 0o644)
}

func FuzzChdir(f *testing.F) {
	f.Chdir(f.TempDir())
	_ = os.WriteFile("out.txt", nil, 0o644)
}

func chdirHelper(tb testing.TB) {
	tb.Chdir(tb.TempDir())
	_ = os.WriteFile("out.txt", nil, 0o644)
}

func TestOsChdirIsNotExempt(t *testing.T) {
	_ = os.Chdir(t.TempDir())
	_ = os.WriteFile("os-chdir.txt", nil, 0o644) // want `test writes to relative path "os-chdir\.txt"`
}

type suite struct{ *testing.T }

// A Chdir reached through a struct that embeds *testing.T is not recognised
// (design D115), so the function is not exempt and the write is reported.
func TestChdirThroughAWrapper(t *testing.T) {
	s := suite{t}
	s.Chdir(s.TempDir())
	_ = os.WriteFile("wrapped.txt", nil, 0o644) // want `test writes to relative path "wrapped\.txt"`
}

func TestLiteralWithoutChdir(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		_ = os.WriteFile("literal.txt", nil, 0o644) // want `test writes to relative path "literal\.txt"`
	})
}

// A function with no body, one implemented in assembly, has nothing to check.
func implementedElsewhere()

// A helper is judged by its own body, whatever its callers do.
func writeHelper() {
	_ = os.WriteFile("helper.txt", nil, 0o644) // want `test writes to relative path "helper\.txt"`
}

var packageLevel = os.WriteFile("package.txt", nil, 0o644) // want `test writes to relative path "package\.txt"`
