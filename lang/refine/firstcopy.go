// A list or dictionary that a function or fold only reads and replaces with updates of itself
// is seen by nobody else while the loop runs: it is copied once (O(1) editor-seal for Dict,
// slice Clone on first write for List) and written in place from then on.
package refine

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// onceable are the list updates that keep the list's own storage, so that one copy serves them all.
var onceable = []string{"Set", "Swap", "Update", "Reverse", "ReversePrefix"}

// onceableDict are the dictionary updates that mutate owned B-tree nodes in place after an O(1) Clone.
var onceableDict = []string{"Set", "Remove"}

// firstCopy gives each qualifying list/dict loop parameter, local dict loop accumulator, and
// dict-accumulator Fold its single copy-on-entry so every subsequent update writes in place.
func (r *refiner) firstCopy(file *ast.File) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		for _, field := range fn.Type.Params.List {
			for _, name := range field.Names {
				if p := r.info.Defs[name]; p != nil && isList(p.Type()) {
					kind := types.Unalias(p.Type()).(*types.Named).Obj().Name()
					if kind == "List" {
						r.copyOnce(fn, name.Name, p, onceable, false)
					} else if kind == "Dict" {
						r.copyOnce(fn, name.Name, p, onceableDict, true)
					}
				}
			}
		}
		// Dict-accumulator Fold calls over a Dict (e.g. `d.Fold(d, func(acc Dict, ...) Dict { ... })`
		// as in `cdjs.handleNewFrame`). Note: we intentionally skip single-element List folds/loops
		// updating a struct field (like `docs_file.m2__indexed` where `keysFor` usually has 1 key),
		// because sealing + allocating `own()`'s `+4` node slack per 1-key update costs more than
		// persistent exact-sized `Set`.
		r.copyOnceDictFolds(fn.Body)
	}
}

// copyOnce rewrites one parameter's updates, if every use of it is one this can follow.
func (r *refiner) copyOnce(fn *ast.FuncDecl, name string, p types.Object, allowedOps []string, isDict bool) {
	// the parameter, and the name each turn of the loop gives it: `q := p`
	// Only accept immutable per-turn aliases (never reassigned, incremented, or addressed) (R1).
	names := map[types.Object]bool{p: true}
	reassigned := map[types.Object]bool{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE {
				for _, l := range x.Lhs {
					if o := r.object(l); o != nil && o != p {
						reassigned[o] = true
					}
				}
			}
		case *ast.IncDecStmt:
			if o := r.object(x.X); o != nil {
				reassigned[o] = true
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if o := r.object(x.X); o != nil {
					reassigned[o] = true
				}
			}
		}
		return true
	})
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
			left, named := a.Lhs[0].(*ast.Ident)
			right, ok := a.Rhs[0].(*ast.Ident)
			if named && ok && r.info.Uses[right] == p {
				if def := r.info.Defs[left]; def != nil && !reassigned[def] {
					names[def] = true
				}
			}
		}
		return true
	})
	is := func(e ast.Expr) (*ast.Ident, bool) {
		id, ok := e.(*ast.Ident)
		return id, ok && names[r.info.Uses[id]]
	}
	itself := func(e ast.Expr) (*ast.Ident, bool) {
		id, ok := e.(*ast.Ident)
		return id, ok && r.info.Uses[id] == p
	}
	mentions := func(e ast.Node) (found bool) {
		ast.Inspect(e, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			found = found || ok && names[r.info.Uses[id]]
			return !found
		})
		return found
	}
	followed := map[*ast.Ident]bool{}
	updates := map[ast.Stmt]*ast.SelectorExpr{}
	looped, held := false, false
	var walk func(n ast.Node, inLoop bool)
	walk = func(n ast.Node, inLoop bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncLit:
				held = held || mentions(x) // a closure may outlive the writes
				return false
			case *ast.RangeStmt:
				held = held || inLoop && mentions(x) // a write there would not end the turn
			case *ast.ForStmt:
				held = held || inLoop && mentions(x)
				if x != nil && !inLoop {
					walk(x.Body, true)
					if x.Cond != nil {
						walk(x.Cond, true)
					}
					held = held || x.Init != nil && mentions(x.Init) || x.Post != nil && mentions(x.Post)
					return false
				}
			case *ast.ReturnStmt:
				// Returning p directly or inside a composite literal exits fn immediately,
				// so fn can never mutate p again afterwards. If an earlier turn wrote to p,
				// the guard cloned it first; if no turn wrote, returning the caller's value is safe.
				var allowReturn func(e ast.Expr)
				allowReturn = func(e ast.Expr) {
					switch y := ast.Unparen(e).(type) {
					case *ast.Ident:
						if names[r.info.Uses[y]] {
							followed[y] = true
						}
					case *ast.CompositeLit:
						for _, el := range y.Elts {
							if kv, ok := el.(*ast.KeyValueExpr); ok {
								allowReturn(kv.Value)
							} else {
								allowReturn(el)
							}
						}
					}
				}
				for _, res := range x.Results {
					allowReturn(res)
				}
			case *ast.CallExpr: // reading an item, or how many there are
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
					readOk := (!isDict && (sel.Sel.Name == "At" || sel.Sel.Name == "Len" || sel.Sel.Name == "GetOr")) ||
						(isDict && (sel.Sel.Name == "Get" || sel.Sel.Name == "GetOr" || sel.Sel.Name == "Size" || sel.Sel.Name == "Contains" || sel.Sel.Name == "FloorKey" || sel.Sel.Name == "CeilingKey"))
					if readOk {
						if id, ok := is(sel.X); ok {
							followed[id] = true
						}
					}
				}
			case *ast.AssignStmt:
				if len(x.Lhs) != len(x.Rhs) {
					return true
				}
				for i := range x.Lhs {
					// giving the collection its name for the turn, or saying it is not read
					if id, ok := is(x.Rhs[i]); ok {
						if left, named := x.Lhs[i].(*ast.Ident); named && (left.Name == "_" || names[r.info.Defs[left]]) {
							followed[id] = true
						}
					}
					if x.Tok != token.ASSIGN {
						continue
					}
					left, ok := itself(x.Lhs[i])
					if !ok {
						continue
					}
					if same, ok := is(x.Rhs[i]); ok { // handed to the next turn as it is
						followed[left], followed[same] = true, true
						continue
					}
					call, ok := x.Rhs[i].(*ast.CallExpr)
					if !ok {
						continue
					}
					sel, ok := call.Fun.(*ast.SelectorExpr)
					if !ok || !slices.Contains(allowedOps, sel.Sel.Name) {
						continue
					}
					receiver, ok := is(sel.X)
					// Go evaluates left to right: a value beside this one would be read after the write.
					// Also reject duplicate updates to p in the same AssignStmt (R1).
					beside := slices.ContainsFunc(x.Rhs, func(e ast.Expr) bool { return e != x.Rhs[i] && mentions(e) })
					if _, dup := updates[x]; dup {
						held = true
					} else if ok && !beside {
						followed[left], followed[receiver] = true, true
						updates[x] = sel
						looped = looped || inLoop
					}
				}
			}
			return true
		})
	}
	walk(fn.Body, false)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && names[r.info.Uses[id]] && !followed[id] {
			held = true
		}
		return !held
	})
	// a write must be a turn's last act: the turn's own name would show it to a later read
	last := 0
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		var list []ast.Stmt
		switch x := n.(type) {
		case *ast.BlockStmt:
			list = x.List
		case *ast.CaseClause:
			list = x.Body
		}
		for i := range list {
			if _, ok := updates[list[i]]; ok && i+1 < len(list) {
				if b, ok := list[i+1].(*ast.BranchStmt); ok && b.Tok == token.CONTINUE && b.Label == nil {
					last++
				}
			}
		}
		return true
	})
	if held || !looped || last != len(updates) {
		return // returned, stored, passed on, or only updated once: left as it is
	}
	// For Dict parameters, `Dict.Clone()` is O(1) (sealing the caller's editor without copying
	// the B-tree). Cloning into a fresh local `cur__<name> := <name>.Clone()` on entry leaves
	// parameter `<name>` strictly read-only (`readsOnly["Clone"]`), so a subsequent `inPlace`
	// pass proves callers only borrow `<name>` (e.g. `basic.bindFuncParams` no longer poisons
	// `st.Values` across the entire interpreter!).
	if isDict {
		curName := "cur__" + name
		for _, sel := range updates {
			sel.Sel = ident(ownedForm[sel.Sel.Name])
			r.counts["copied-once-inside"]++
		}
		// Replace every use of parameter `p` (and retarget updates) with `curName`.
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && r.info.Uses[id] == p {
				id.Name = curName
			}
			return true
		})
		for _, sel := range updates {
			sel.X = ident(curName)
		}
		initClone := &ast.AssignStmt{
			Lhs: []ast.Expr{ident(curName)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(name), Sel: ident("Clone")}}},
		}
		fn.Body.List = slices.Insert(fn.Body.List, 0, ast.Stmt(initClone))
		return
	}

	// For List parameters that are NEVER returned (like `fannkuch.flips`), copy-on-first-write
	// into a fresh local `cur__<name> := <name>` keeps parameter `<name>` strictly read-only,
	// letting a subsequent `inPlace` pass prove callers keep exclusive ownership of `<name>`
	// (unlocking `p.RotateLeftPrefixOwned` in `fannkuch.rotate`!).
	returnedP := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if ret, ok := n.(*ast.ReturnStmt); ok && mentions(ret) {
			returnedP = true
			return false
		}
		return !returnedP
	})
	targetName := name
	var prelude []ast.Stmt
	mine := ident("mine__" + name)
	prelude = append(prelude, &ast.AssignStmt{Lhs: []ast.Expr{mine}, Tok: token.DEFINE, Rhs: []ast.Expr{ident("false")}})
	var stackBufName string
	var stackElemExpr ast.Expr
	if !returnedP {
		targetName = "cur__" + name
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && r.info.Uses[id] == p {
				id.Name = targetName
			}
			return true
		})
		prelude = append(prelude, &ast.AssignStmt{
			Lhs: []ast.Expr{ident(targetName)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{ident(name)},
		})
		// OPT-M2: for non-escaping List copies of scalar/no-pointer element types (e.g.
		// `fannkuch.flips` copying 9-element `List[Int]` 322k times), back copies <= 32
		// elements on a fixed stack array `[32]T` for zero heap allocations.
		if elemT := listElemType(p.Type()); isSmallStackElem(elemT) {
			if ee := typeToASTExpr(elemT); ee != nil {
				stackBufName = "buf__" + name
				stackElemExpr = ee
				prelude = append(prelude, &ast.DeclStmt{Decl: &ast.GenDecl{
					Tok: token.VAR,
					Specs: []ast.Spec{&ast.ValueSpec{
						Names: []*ast.Ident{ident(stackBufName)},
						Type:  &ast.ArrayType{Len: &ast.BasicLit{Kind: token.INT, Value: "32"}, Elt: cloneExprPlain(ee)},
					}},
				}})
			}
		}
	}
	guard := func() ast.Stmt {
		cloneStmt := &ast.AssignStmt{Lhs: []ast.Expr{ident(targetName)}, Tok: token.ASSIGN, Rhs: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(targetName), Sel: ident("Clone")}}}}
		var copyBody []ast.Stmt
		if stackBufName != "" {
			fastAssign := &ast.AssignStmt{
				Lhs: []ast.Expr{ident(targetName)},
				Tok: token.ASSIGN,
				Rhs: []ast.Expr{&ast.CompositeLit{
					Type: &ast.IndexExpr{X: &ast.SelectorExpr{X: ident("rt"), Sel: ident("List")}, Index: cloneExprPlain(stackElemExpr)},
					Elts: []ast.Expr{&ast.KeyValueExpr{
						Key: ident("Items"),
						Value: &ast.CallExpr{
							Fun: ident("append"),
							Args: []ast.Expr{
								&ast.SliceExpr{X: ident(stackBufName), High: &ast.BasicLit{Kind: token.INT, Value: "0"}},
								&ast.SelectorExpr{X: ident(targetName), Sel: ident("Items")},
							},
							Ellipsis: 1,
						},
					}},
				}},
			}
			copyBody = []ast.Stmt{
				&ast.IfStmt{
					Cond: &ast.BinaryExpr{
						X:  &ast.CallExpr{Fun: ident("len"), Args: []ast.Expr{&ast.SelectorExpr{X: ident(targetName), Sel: ident("Items")}}},
						Op: token.LEQ,
						Y:  &ast.CallExpr{Fun: ident("len"), Args: []ast.Expr{ident(stackBufName)}},
					},
					Body: &ast.BlockStmt{List: []ast.Stmt{fastAssign}},
					Else: &ast.BlockStmt{List: []ast.Stmt{cloneStmt}},
				},
				&ast.AssignStmt{Lhs: []ast.Expr{mine}, Tok: token.ASSIGN, Rhs: []ast.Expr{ident("true")}},
			}
		} else {
			copyBody = []ast.Stmt{
				cloneStmt,
				&ast.AssignStmt{Lhs: []ast.Expr{mine}, Tok: token.ASSIGN, Rhs: []ast.Expr{ident("true")}},
			}
		}
		return &ast.IfStmt{Cond: &ast.UnaryExpr{Op: token.NOT, X: mine}, Body: &ast.BlockStmt{List: copyBody}}
	}
	before := func(list []ast.Stmt) []ast.Stmt {
		for i := len(list) - 1; i >= 0; i-- {
			if sel, ok := updates[list[i]]; ok {
				// Always retarget the receiver to the cloned variable `targetName`
				// (rather than any per-turn alias `q := p__` bound before the guard ran).
				sel.X = ident(targetName)
				sel.Sel = ident(ownedForm[sel.Sel.Name])
				list = slices.Insert(list, i, guard())
				r.counts["copied-once-inside"]++
				delete(updates, list[i+1])
			}
		}
		return list
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BlockStmt:
			x.List = before(x.List)
		case *ast.CaseClause:
			x.Body = before(x.Body)
		}
		return true
	})
	fn.Body.List = slices.Insert(fn.Body.List, 0, prelude...)
}

// copyOnceDictFolds handles `d.Fold(startDict, func(acc Dict, ...) Dict { ... })` where
// `startDict` is shared (such as `d.Fold(d, ...)` in `cdjs.handleNewFrame`).
// Replacing `startDict` with `startDict.Clone()` (O(1)) leaves the iterated Dict untouched
// while giving `acc` a private editor so every `acc.Set`/`acc.Remove` in return position
// becomes `SetOwned`/`RemoveOwned`.
func (r *refiner) copyOnceDictFolds(body *ast.BlockStmt) {
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		fun := ast.Unparen(call.Fun)
		if idx, ok := fun.(*ast.IndexExpr); ok {
			fun = ast.Unparen(idx.X)
		}
		sel, ok := fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Fold" || !library(r.info.TypeOf(sel.X), "Dict") {
			return true
		}
		if !library(r.info.TypeOf(call.Args[0]), "Dict") {
			return true
		}
		step, ok := ast.Unparen(call.Args[1]).(*ast.FuncLit)
		if !ok || step.Body == nil || step.Type.Params == nil || len(step.Type.Params.List) == 0 || len(step.Type.Params.List[0].Names) == 0 {
			return true
		}
		accId := step.Type.Params.List[0].Names[0]
		accObj := r.info.Defs[accId]
		if accObj == nil || !library(accObj.Type(), "Dict") {
			return true
		}
		// Inspect all uses of accObj inside step.Body:
		//  - Must never be captured by a nested closure or assigned/addressed.
		//  - Every use must be either:
		//    (a) a read-only method call (`Get`, `GetOr`, `Size`, `Contains`, `FloorKey`, `CeilingKey`),
		//    (b) directly returned (`return acc`), or
		//    (c) the receiver of a direct return update (`return acc.Set(...)` / `return acc.Remove(...)`).
		var updates []*ast.SelectorExpr
		safe := true
		walk(step.Body, func(m ast.Node, parents []ast.Node) {
			if !safe {
				return
			}
			id, isId := m.(*ast.Ident)
			if !isId || r.info.Uses[id] != accObj {
				return
			}
			if inside[*ast.FuncLit](parents) {
				safe = false
				return
			}
			p := parents[len(parents)-1]
			if ret, ok := p.(*ast.ReturnStmt); ok && len(ret.Results) == 1 && ast.Unparen(ret.Results[0]) == id {
				return
			}
			if s, ok := p.(*ast.SelectorExpr); ok && s.X == id {
				switch s.Sel.Name {
				case "Get", "GetOr", "Size", "Contains", "FloorKey", "CeilingKey":
					return
				case "Set", "Remove":
					// Must be `return acc.Set(...)` / `return acc.Remove(...)` with no other use of acc in args.
					if len(parents) >= 3 {
						if c, okC := parents[len(parents)-2].(*ast.CallExpr); okC && c.Fun == s {
							if ret, okR := parents[len(parents)-3].(*ast.ReturnStmt); okR && len(ret.Results) == 1 && ast.Unparen(ret.Results[0]) == c {
								for _, a := range c.Args {
									if r.uses(a, accObj) {
										safe = false
										return
									}
								}
								updates = append(updates, s)
								return
							}
						}
					}
				}
			}
			safe = false
		})
		if !safe || len(updates) == 0 {
			return true
		}
		// Clone startDict once (O(1) editor seal) and rewrite every return update to owned form.
		call.Args[0] = &ast.CallExpr{Fun: &ast.SelectorExpr{X: call.Args[0], Sel: ident("Clone")}}
		for _, u := range updates {
			u.Sel = ident(ownedForm[u.Sel.Name])
			r.counts["copied-once-inside"]++
		}
		return true
	})
}
