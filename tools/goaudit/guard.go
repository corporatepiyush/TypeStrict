// What a mutex guards is rarely written down. It can be read off the code: a field written
// while the lock is held is one the lock is for, and touching it elsewhere without the lock is
// the commonest missing-lock fix in the projects these checks are scored against.
package main

import (
	"go/ast"
	"go/types"
	"regexp"
	"slices"
	"strings"
)

// hasMutex reports a struct that carries a lock of its own.
func hasMutex(t types.Type) bool {
	s := structOf(t)
	if s == nil {
		return false
	}
	for f := range s.Fields() {
		if n, ok := types.Unalias(f.Type()).(*types.Named); ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "sync" &&
			(n.Obj().Name() == "Mutex" || n.Obj().Name() == "RWMutex") {
			return true
		}
	}
	return false
}

// method is what one method does with its receiver's fields.
type method struct {
	decl    *ast.FuncDecl
	fn      *types.Func
	locks   bool
	touched map[*types.Var][]*ast.SelectorExpr
	written map[*types.Var]bool
}

// guards checks every type that has a mutex, over all its methods together.
func (u *unit) guards() {
	byType := map[*types.Struct][]*method{}
	for fn, d := range u.funcs {
		self := u.receiverOf(d)
		if self == nil || d.Body == nil || !hasMutex(self.Type()) {
			continue
		}
		m := &method{decl: d, fn: fn, touched: map[*types.Var][]*ast.SelectorExpr{}, written: map[*types.Var]bool{}}
		ast.Inspect(d.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if on, name := methodOn(x); on != nil && (name == "Lock" || name == "RLock") && u.named(x, "sync.Mutex.", "sync.RWMutex.") {
					m.locks = m.locks || u.root(on) == self
				}
			case *ast.SelectorExpr:
				s := u.info.Selections[x]
				if s != nil && s.Kind() == types.FieldVal && u.object(x.X) == self {
					if v := s.Obj().(*types.Var); !isSync(v.Type()) {
						m.touched[v] = append(m.touched[v], x)
					}
				}
			}
			for _, target := range written(n) {
				e := ast.Unparen(target)
				if i, ok := e.(*ast.IndexExpr); ok {
					e = i.X
				}
				if sel, ok := e.(*ast.SelectorExpr); ok && u.object(sel.X) == self {
					if s := u.info.Selections[sel]; s != nil && s.Kind() == types.FieldVal {
						m.written[s.Obj().(*types.Var)] = true
					}
				}
			}
			return true
		})
		key := structOf(self.Type())
		byType[key] = append(byType[key], m)
	}
	for _, methods := range byType {
		guarded := map[*types.Var]bool{}
		for _, m := range methods {
			if m.locks {
				for v := range m.written {
					guarded[v] = true
				}
			}
		}
		locking := map[*types.Func]bool{}
		for _, m := range methods {
			locking[m.fn] = m.locks
		}
		// who holds the lock without taking it: said so by name or comment, or only ever called
		// by holders, however far back that goes
		held := map[*types.Func]bool{}
		for _, m := range methods {
			held[m.fn] = m.locks || strings.HasSuffix(strings.ToLower(m.decl.Name.Name), "locked") ||
				m.decl.Doc != nil && saysHeld.MatchString(m.decl.Doc.Text())
		}
		for changed := true; changed; {
			changed = false
			for _, m := range methods {
				if !held[m.fn] && len(u.calls[m.fn]) > 0 && !slices.ContainsFunc(u.calls[m.fn], func(c *ast.CallExpr) bool {
					return !held[u.declared(c)]
				}) {
					held[m.fn], changed = true, true
				}
			}
		}
		for _, m := range methods {
			for v, places := range m.touched {
				if guarded[v] && !held[m.fn] {
					u.mark(places[0], "field-guarded-elsewhere")
				}
			}
		}
	}
}

// saysHeld matches the comments that say a function is called with the lock already taken.
var saysHeld = regexp.MustCompile(`(?i)(must (be )?h[eo]ld|holding|hold(s)? [\w.]*(mu|mutex|lock)|assumes? .*locked|with [\w. ]*(mu|mutex|lock)[\w.]* held|(mu|mutex|lock) (is |must be )?(held|locked))`)

// isSync reports the lock and its relatives, which guard themselves.
func isSync(t types.Type) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && (n.Obj().Pkg().Path() == "sync" || n.Obj().Pkg().Path() == "sync/atomic")
}

func init() {
	pathCheck("path", "field-guarded-elsewhere", "written under the mutex in another method, touched here without it")
}
