package lint

import (
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestHardware applies the rule to every package under hw/.
func TestHardware(t *testing.T) {
	const root = ".."
	fset := token.NewFileSet()
	pkgs := map[string][]*ast.File{}
	err := filepath.WalkDir(filepath.Join(root, "hw"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		pkgs[filepath.ToSlash(rel)] = append(pkgs[filepath.ToSlash(rel)], f)
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("no hw/ directory yet")
	}
	if err != nil {
		t.Fatal(err)
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	for pkg, files := range pkgs {
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
		if _, err := conf.Check(pkg, fset, files, info); err != nil {
			t.Errorf("%s does not compile: %v", pkg, err)
			continue
		}
		for _, p := range check(fset, files, info, pkg) {
			t.Error(p)
		}
	}
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name, code string
		want       int
	}{
		{"nand is exempt", `func Nand(a, b bool) bool { return !(a && b) }`, 0},
		{"nand method is not", `type T struct{}; func (T) Nand(a, b bool) bool { return !(a && b) }`, 2},
		{"composition", `func f(a bool) bool { return g(a, true) }; func g(a, b bool) bool { return b }`, 0},
		{"wiring", `func f(a [16]bool) (o [16]bool) { for i := 0; i < 16; i++ { if i > 0 && !(i == 9) { o[i] = a[i-1] } }; return }`, 0},
		{"range", `func f(a [16]bool) (o [16]bool) { for i := range a { o[i] = a[15-i] }; return }`, 0},
		{"and", `func f(a, b bool) bool { return a && b }`, 1},
		{"or", `func f(a, b bool) bool { return a || b }`, 1},
		{"not", `func f(a bool) bool { return !a }`, 1},
		{"equal", `func f(a, b bool) bool { return a == b }`, 1},
		{"not equal to constant", `func f(a bool) bool { return a != true }`, 1},
		{"named type", `type S bool; func f(a, b S) S { return a && b }`, 1},
		{"bus equal", `type W [16]bool; func f(a, b W) bool { return a == b }`, 1},
		{"struct equal", `type R struct{ q bool }; func f(a, b R) bool { return a == b }`, 1},
		{"if", `func f(a, b bool) bool { if a { return b }; return false }`, 1},
		{"switch", `func f(a bool) int { switch a { case true: return 1 }; return 0 }`, 1},
		{"switch case", `func f(a bool) int { switch { case a: return 1 }; return 0 }`, 1},
		{"for", `func f(a bool) { for a { } }`, 1},
		{"closure", `var f = func(a, b bool) bool { return a && b }`, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "x.go", "package gate\n"+tt.code, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
			if _, err := new(types.Config).Check("gate", fset, []*ast.File{f}, info); err != nil {
				t.Fatal(err)
			}
			if got := check(fset, []*ast.File{f}, info, "hw/gate"); len(got) != tt.want {
				t.Errorf("got %d problems, want %d: %q", len(got), tt.want, got)
			}
		})
	}
}
