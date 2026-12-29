// Command absenceonly reports tracked Go test functions that check only that a
// variable does not contain a substring or subslice, without also checking what
// that variable must hold or that it is not empty.
package main

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// gitTimeout bounds the git ls-files call.
const gitTimeout = 30 * time.Second

// maxFiles bounds the number of tracked test files checked in one run.
const maxFiles = 20000

// maxNodes bounds each parsed tree and all subsequent traversals over its nodes.
const maxNodes = 1000000

// checker reports findings in one file using physical source lines.
type checker struct {
	fset     *token.FileSet
	path     string
	out      io.Writer
	findings int
}

// main runs absenceonly and exits 1 on any finding or error.
func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		log.New(os.Stderr, "absenceonly: ", 0).Fatal(err)
	}
}

// run checks tracked test files under -root DIR and returns an error on any finding.
func run(ctx context.Context, args []string, out io.Writer) (err error) {
	if len(args) != 2 || args[0] != "-root" {
		return errors.New("usage: absenceonly -root DIR")
	}
	files, err := trackedTestFiles(ctx, args[1])
	if err != nil {
		return err
	}
	// Why: os.Root confines reads to DIR, including symlink targets.
	root, err := os.OpenRoot(args[1])
	if err != nil {
		return fmt.Errorf("open %s: %w", args[1], err)
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", args[1], closeErr)
		}
	}()
	return check(root, files, out)
}

// trackedTestFiles lists slash-separated test paths relative to dir.
func trackedTestFiles(ctx context.Context, dir string) ([]string, error) {
	body, err := gitout.Output(ctx, dir, gitTimeout, "ls-files", "-z", "--", "*_test.go")
	if err != nil {
		return nil, fmt.Errorf("list test files in %s: %w", dir, err)
	}
	body = strings.TrimSuffix(body, "\x00")
	if body == "" {
		return nil, fmt.Errorf("no tracked test files under %s", dir)
	}
	files := strings.Split(body, "\x00")
	if len(files) > maxFiles {
		return nil, fmt.Errorf("%d tracked test files under %s, more than %d", len(files), dir, maxFiles)
	}
	return files, nil
}

// check reports every absence-only check in files and returns an error when any were found.
func check(root *os.Root, files []string, out io.Writer) error {
	var findings int
	for _, path := range files {
		c := checker{fset: token.NewFileSet(), path: path, out: out}
		if err := c.checkFile(root); err != nil {
			return err
		}
		findings += c.findings
	}
	if findings > 0 {
		return fmt.Errorf("%d absence-only check(s)", findings)
	}
	if _, err := fmt.Fprintf(out, "absenceonly: %d test file(s) without absence-only checks\n", len(files)); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// checkFile parses one confined test file and checks each function declaration independently.
func (c *checker) checkFile(root *os.Root) error {
	src, err := root.ReadFile(c.path)
	if err != nil {
		return fmt.Errorf("read %s: %w", c.path, err)
	}
	file, err := parser.ParseFile(c.fset, c.path, src, parser.SkipObjectResolution)
	if err != nil {
		return fmt.Errorf("parse %s: %w", c.path, err)
	}
	if err := boundNodes(file); err != nil {
		return fmt.Errorf("check %s: %w", c.path, err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		if err := c.checkFunc(fn); err != nil {
			return err
		}
	}
	return nil
}

// boundNodes rejects trees larger than maxNodes before scanning any child lists.
func boundNodes(file *ast.File) error {
	var count int
	for range ast.Preorder(file) {
		count++
		if count > maxNodes {
			return fmt.Errorf("more than %d syntax nodes", maxNodes)
		}
	}
	return nil
}

// checkFunc reports absence-only checks inside fn whose variable fn never otherwise compares.
func (c *checker) checkFunc(fn *ast.FuncDecl) error {
	compared := comparedVars(fn.Body)
	for node := range ast.Preorder(fn.Body) {
		stmt, ok := node.(*ast.IfStmt)
		if !ok {
			continue
		}
		name := containsVar(stmt.Cond)
		if name == "" || compared[name] || !bodyFails(stmt.Body) {
			continue
		}
		if err := c.report(stmt.Pos(), fn.Name.Name, name); err != nil {
			return err
		}
	}
	return nil
}

// report writes one finding line naming file, physical line, function, variable and fix text.
func (c *checker) report(pos token.Pos, fnName, varName string) error {
	line := c.fset.PositionFor(pos, false).Line
	_, err := fmt.Fprintf(
		c.out,
		"%s:%d: %s checks only absence on %s; also check what %s must hold, or that it is not empty\n",
		c.path,
		line,
		fnName,
		varName,
		varName,
	)
	if err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	c.findings++
	return nil
}

// comparedVars collects variables compared with == or != or negated !strings.Contains / !bytes.Contains.
func comparedVars(body *ast.BlockStmt) map[string]bool {
	compared := make(map[string]bool)
	for node := range ast.Preorder(body) {
		switch expr := node.(type) {
		case *ast.BinaryExpr:
			recordEqualityVars(compared, expr)
		case *ast.UnaryExpr:
			if expr.Op == token.NOT {
				recordVar(compared, containsVar(expr.X))
			}
		}
	}
	return compared
}

// recordEqualityVars records variables appearing as operands (or len(v)) of == or !=.
func recordEqualityVars(compared map[string]bool, expr *ast.BinaryExpr) {
	if expr.Op != token.EQL && expr.Op != token.NEQ {
		return
	}
	recordVar(compared, operandVar(expr.X))
	recordVar(compared, operandVar(expr.Y))
}

// recordVar marks name in compared when name is non-empty.
func recordVar(compared map[string]bool, name string) {
	if name != "" {
		compared[name] = true
	}
}

// operandVar extracts a variable name from an == or != operand: v, string(v), []byte(v) or len(v).
func operandVar(expr ast.Expr) string {
	expr = ast.Unparen(expr)
	if name := targetVar(expr); name != "" {
		return name
	}
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return ""
	}
	if plainIdent(call.Fun) == "len" {
		return targetVar(call.Args[0])
	}
	return ""
}

// containsVar returns the first-argument variable name of strings.Contains(T, X) or bytes.Contains(T, X).
func containsVar(expr ast.Expr) string {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return ""
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Contains" {
		return ""
	}
	pkg := plainIdent(sel.X)
	if pkg != "strings" && pkg != "bytes" {
		return ""
	}
	return targetVar(call.Args[0])
}

// targetVar returns v when expr is a plain variable v, string(v) or []byte(v).
func targetVar(expr ast.Expr) string {
	expr = ast.Unparen(expr)
	if name := plainIdent(expr); name != "" {
		return name
	}
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return ""
	}
	if plainIdent(call.Fun) == "string" || isByteSliceType(call.Fun) {
		return plainIdent(call.Args[0])
	}
	return ""
}

// isByteSliceType reports whether expr is the slice type []byte.
func isByteSliceType(expr ast.Expr) bool {
	arr, ok := ast.Unparen(expr).(*ast.ArrayType)
	return ok && arr.Len == nil && plainIdent(arr.Elt) == "byte"
}

// plainIdent returns the identifier name when expr is a non-blank identifier.
func plainIdent(expr ast.Expr) string {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok || ident.Name == "_" {
		return ""
	}
	return ident.Name
}

// bodyFails reports whether body executes a call to Error, Errorf, Fatal, Fatalf, Fail or FailNow.
func bodyFails(body *ast.BlockStmt) bool {
	for node := range ast.Preorder(body) {
		if call := stmtCall(node); isFailCall(call) {
			return true
		}
	}
	return false
}

// stmtCall returns the call expression executed by an expression, defer or go statement.
func stmtCall(node ast.Node) *ast.CallExpr {
	switch stmt := node.(type) {
	case *ast.ExprStmt:
		call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
		return call
	case *ast.DeferStmt:
		return stmt.Call
	case *ast.GoStmt:
		return stmt.Call
	default:
		return nil
	}
}

// isFailCall reports whether call invokes Error, Errorf, Fatal, Fatalf, Fail or FailNow on a receiver.
func isFailCall(call *ast.CallExpr) bool {
	if call == nil {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	switch sel.Sel.Name {
	case "Error", "Errorf", "Fatal", "Fatalf", "Fail", "FailNow":
		return true
	default:
		return false
	}
}
