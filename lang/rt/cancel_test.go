package rt

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// TestCancellableEntrypointsExhaustive proves via AST call-graph reachability over
// lang/rt/*.go that NO exported function or method outside the exact set recognized
// by Stage-2's `elideChecks` pass can ever construct a cancellable rt.Env (non-nil stop).
//
// If a new cancellable runtime API is ever added to lang/rt, this test fails loudly
// so Stage-2's `cancellableRT` table in lang/refine/loops.go is updated in lockstep.
func TestCancellableEntrypointsExhaustive(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test file")
	}
	dir := filepath.Dir(file)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	calls := map[string]map[string]bool{}
	direct := map[string]bool{}
	exported := map[string]bool{}

	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		parsed, err := goparser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			fname := fn.Name.Name
			if fn.Name.IsExported() {
				exported[fname] = true
			}
			if calls[fname] == nil {
				calls[fname] = map[string]bool{}
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					switch fun := ast.Unparen(x.Fun).(type) {
					case *ast.Ident:
						calls[fname][fun.Name] = true
						if fun.Name == "stoppable" {
							direct[fname] = true
						}
					case *ast.SelectorExpr:
						calls[fname][fun.Sel.Name] = true
					case *ast.IndexExpr:
						if id, ok := fun.X.(*ast.Ident); ok {
							calls[fname][id.Name] = true
						}
					case *ast.IndexListExpr:
						if id, ok := fun.X.(*ast.Ident); ok {
							calls[fname][id.Name] = true
						}
					}
				case *ast.CompositeLit:
					if id, ok := x.Type.(*ast.Ident); ok && id.Name == "frame" && fname != "stoppable" && fname != "Provide" {
						// Any unexpected frame constructor other than stoppable/Provide (which copies outer stop)
						direct[fname] = true
					}
				}
				return true
			})
		}
	}

	// Fixed-point propagation: if caller calls callee and callee can create a stoppable Env,
	// caller can too.
	canCancel := map[string]bool{"stoppable": true}
	for k := range direct {
		canCancel[k] = true
	}
	for changed := true; changed; {
		changed = false
		for caller, callees := range calls {
			if canCancel[caller] {
				continue
			}
			for callee := range callees {
				if canCancel[callee] {
					canCancel[caller] = true
					changed = true
					break
				}
			}
		}
	}

	// Must stay in exact sync with `cancellableRT` in lang/refine/loops.go.
	allowed := map[string]bool{
		"Both":         true,
		"Fork":         true,
		"Listening":    true,
		"Parallel":     true,
		"Scoped":       true,
		"Serve":        true,
		"Timeout_":     true,
		"Together":     true,
		"WithListener": true,
		"WithServer":   true,
	}

	var unexpected []string
	for name := range exported {
		if canCancel[name] && !allowed[name] {
			unexpected = append(unexpected, name)
		}
	}
	slices.Sort(unexpected)
	if len(unexpected) > 0 {
		t.Fatalf("exported lang/rt functions can create cancellable Env but are missing from cancellableRT allowlist: %v", unexpected)
	}
}
