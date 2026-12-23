// Package lint checks that hardware is built only from the two primitives.
//
// A signal is any value of type bool, or an array, slice or struct holding one.
// Hardware code may move signals around, but may not compute with them: no
// logical or comparison operators, and no branching on their value. Integer
// expressions such as loop counters and bus indexes are not signals.
package lint

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// exempt lists the functions that may compute with signals, by package path
// relative to the module and function name.
var exempt = map[string]bool{
	"hw/gate.Nand": true,
}

// check returns a message for each place that computes with a signal.
func check(fset *token.FileSet, files []*ast.File, info *types.Info, pkg string) []string {
	var problems []string
	report := func(pos token.Pos, what string) {
		problems = append(problems, fmt.Sprintf("%s: %s; build it from Nand instead", fset.Position(pos), what))
	}
	branch := func(e ast.Expr) {
		if e != nil && isSignal(info, e) {
			report(e.Pos(), "branch on a signal")
		}
	}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				return n.Recv != nil || !exempt[pkg+"."+n.Name.Name]
			case *ast.UnaryExpr:
				if n.Op == token.NOT && isSignal(info, n.X) {
					report(n.OpPos, "operator ! on a signal")
				}
			case *ast.BinaryExpr:
				if isSignal(info, n.X) || isSignal(info, n.Y) {
					report(n.OpPos, fmt.Sprintf("operator %s on a signal", n.Op))
				}
			case *ast.IfStmt:
				branch(n.Cond)
			case *ast.ForStmt:
				branch(n.Cond)
			case *ast.SwitchStmt:
				branch(n.Tag)
			case *ast.CaseClause:
				for _, e := range n.List {
					branch(e)
				}
			}
			return true
		})
	}
	return problems
}

// isSignal reports whether e is a signal. Constants are not, and nor is the
// result of an operator on things that are not signals, such as i < 16.
func isSignal(info *types.Info, e ast.Expr) bool {
	tv := info.Types[e]
	if tv.Value != nil || tv.IsType() || tv.Type == nil || !holdsBool(tv.Type) {
		return false
	}
	switch e := e.(type) {
	case *ast.ParenExpr:
		return isSignal(info, e.X)
	case *ast.UnaryExpr:
		return e.Op != token.NOT || isSignal(info, e.X)
	case *ast.BinaryExpr:
		return isSignal(info, e.X) || isSignal(info, e.Y)
	}
	return true
}

func holdsBool(t types.Type) bool {
	switch t := t.Underlying().(type) {
	case *types.Basic:
		return t.Info()&types.IsBoolean != 0
	case *types.Array:
		return holdsBool(t.Elem())
	case *types.Slice:
		return holdsBool(t.Elem())
	case *types.Struct:
		for f := range t.Fields() {
			if holdsBool(f.Type()) {
				return true
			}
		}
	}
	return false
}
