// A record in a list, rebuilt with a few fields new, is copied out and copied back whole:
//
//	b := l.At(i)
//	return l.SetOwned(i, Body{X: b.X, Vx: b.Vx + d})
//
// becomes a read through a pointer and a write of what changed:
//
//	b := l.Ref(i)
//	v1 := b.Vx + d
//	if at := l.Slot(i); at != nil { at.Vx = v1 }
//	return l
//
// Only for a list updated in place, so no one else can see the element, and only when every new
// value is worked out before anything is written, so two indices that are equal do no harm.
package refine

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// link is one `SetOwned(at, T{...})` of a chain, with the fields it gives new values.
type link struct {
	at      ast.Expr
	changed []*ast.KeyValueExpr
}

// fieldwise rewrites whole-record updates into writes of the fields that change.
func (r *refiner) fieldwise(file *ast.File) {
	for _, d := range file.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Body != nil {
			ast.Inspect(f.Body, func(n ast.Node) bool {
				if block, ok := n.(*ast.BlockStmt); ok {
					r.fieldsIn(f, block)
				}
				return true
			})
		}
	}
}

// fieldsIn rewrites the statements of one block, one update at a time.
func (r *refiner) fieldsIn(f *ast.FuncDecl, block *ast.BlockStmt) {
	for j := 0; j < len(block.List); j++ {
		var slot *ast.Expr
		switch s := block.List[j].(type) {
		case *ast.ReturnStmt:
			if len(s.Results) == 1 {
				slot = &s.Results[0]
			}
		case *ast.AssignStmt:
			for i := range s.Rhs {
				if _, name, _ := r.method(s.Rhs[i]); name == "SetOwned" || name == "UpdateOwned" {
					slot = &s.Rhs[i]
					break
				}
			}
		}
		if slot == nil {
			continue
		}
		before, list, ok := r.byField(f, block, j, *slot)
		if !ok {
			continue
		}
		*slot = list
		block.List = slices.Insert(block.List, j, before...)
		j += len(before)
		r.counts["by-field"]++
	}
}

// byField gives the statements that do the update `call` field by field, and what stands for it.
func (r *refiner) byField(f *ast.FuncDecl, block *ast.BlockStmt, j int, call ast.Expr) ([]ast.Stmt, *ast.Ident, bool) {
	// the chain, innermost first
	var calls []*ast.CallExpr
	for {
		_, name, c := r.method(call)
		if name != "SetOwned" && name != "UpdateOwned" || len(c.Args) != 2 {
			break
		}
		calls = append(calls, c)
		call = c.Fun.(*ast.SelectorExpr).X
	}
	list, ok := call.(*ast.Ident)
	if !ok || len(calls) == 0 {
		return nil, nil, false
	}
	slices.Reverse(calls)
	of := r.object(list)
	shape := elementStruct(r.info.TypeOf(list))
	if of == nil || shape == nil {
		return nil, nil, false
	}
	mentions := func(n ast.Node, obj types.Object) (count int) {
		ast.Inspect(n, func(m ast.Node) bool {
			if id, ok := m.(*ast.Ident); ok && r.object(id) == obj {
				count++
			}
			return true
		})
		return count
	}
	// the list appears among what the statement works out once, at the root of the chain
	read_ := 0
	switch s := block.List[j].(type) {
	case *ast.AssignStmt:
		for _, v := range s.Rhs {
			read_ += mentions(v, of)
		}
	default:
		read_ = mentions(s, of)
	}
	if read_ != 1 {
		return nil, nil, false
	}
	if len(calls) == 1 {
		if _, name, _ := r.method(calls[0]); name == "UpdateOwned" {
			return r.updateByField(list, calls[0], shape)
		}
	}
	// the elements read before: `x := list.At(k)`, with nothing but such reads touching the list
	type read struct {
		name   string
		index  ast.Expr
		call   *ast.CallExpr
		atStmt int
	}
	reads := map[types.Object]read{}
	for idxStmt, s := range block.List[:j] {
		if a, ok := s.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
			if _, name, c := r.method(a.Rhs[0]); name == "At" && len(c.Args) == 1 {
				if from, ok := c.Fun.(*ast.SelectorExpr).X.(*ast.Ident); ok && r.object(from) == of && steady(c.Args[0]) {
					if x, ok := a.Lhs[0].(*ast.Ident); ok {
						reads[r.object(x)] = read{x.Name, c.Args[0], c, idxStmt}
						continue
					}
				}
			}
		}
		if mentions(s, of) > 0 && len(reads) > 0 {
			return nil, nil, false
		}
	}
	// R4 / R15: verify no index variable `k` used by a read was reassigned, incremented,
	// or addressed between `x := list.At(k)` and statement `j`.
	indexMutated := func(idx ast.Expr, fromStmt int) bool {
		var vars []types.Object
		ast.Inspect(idx, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if obj := r.object(id); obj != nil {
					if _, isVar := obj.(*types.Var); isVar {
						vars = append(vars, obj)
					}
				}
			}
			return true
		})
		if len(vars) == 0 {
			return false
		}
		mut := false
		for _, s := range block.List[fromStmt+1 : j] {
			ast.Inspect(s, func(n ast.Node) bool {
				if mut {
					return false
				}
				switch x := n.(type) {
				case *ast.AssignStmt:
					if x.Tok != token.DEFINE {
						for _, l := range x.Lhs {
							if slices.Contains(vars, r.object(l)) {
								mut = true
							}
						}
					}
				case *ast.IncDecStmt:
					if slices.Contains(vars, r.object(x.X)) {
						mut = true
					}
				case *ast.UnaryExpr:
					if x.Op == token.AND && slices.Contains(vars, r.object(x.X)) {
						mut = true
					}
				}
				return !mut
			})
		}
		return mut
	}
	for x, rd := range reads {
		if indexMutated(rd.index, rd.atStmt) {
			delete(reads, x)
		}
	}
	var links []link
	for _, c := range calls {
		_, name, _ := r.method(c)
		literal, ok := c.Args[1].(*ast.CompositeLit)
		if name != "SetOwned" || !ok || len(literal.Elts) != shape.NumFields() || !steady(c.Args[0]) {
			return nil, nil, false
		}
		one := link{at: c.Args[0]}
		for _, e := range literal.Elts {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok || mentions(kv.Value, of) > 0 {
				return nil, nil, false
			}
			if sel, ok := kv.Value.(*ast.SelectorExpr); ok && sel.Sel.Name == types.ExprString(kv.Key) {
				if x, ok := sel.X.(*ast.Ident); ok {
					if got, held := reads[r.object(x)]; held && r.same(got.index, c.Args[0]) {
						continue // what is there already
					}
				}
			}
			one.changed = append(one.changed, kv)
		}
		links = append(links, one)
	}
	// Two indices may be the same element: then the later write must cover all the earlier one
	// did, as the whole record would have.
	for i := 1; i < len(links); i++ {
		for _, earlier := range links[i-1].changed {
			if !slices.ContainsFunc(links[i].changed, func(kv *ast.KeyValueExpr) bool { return types.ExprString(kv.Key) == types.ExprString(earlier.Key) }) {
				return nil, nil, false
			}
		}
	}
	// R3 & R4: an element read turned into a live `*T` pointer (`Ref`) must be used ONLY by
	// field selections, NEVER captured by a closure (`FuncLit`), NEVER read after the update
	// slot, and NEVER read in a sibling RHS of a multi-assignment statement!
	slotNode := calls[len(calls)-1]
	stmtPos, stmtEnd := block.List[j].Pos(), block.List[j].End()
	slotPos, slotEnd := slotNode.Pos(), slotNode.End()
	for x := range reads {
		uses, fields, blanks := mentions(f.Body, x)-1, 0, 0 // less the definition
		bad := false
		walk(f.Body, func(n ast.Node, parents []ast.Node) {
			if bad {
				return
			}
			id, ok := n.(*ast.Ident)
			if !ok || r.info.Uses[id] != x {
				return
			}
			if inside[*ast.FuncLit](parents) {
				bad = true // R3: closure would capture live mutable *T pointer
				return
			}
			if id.Pos() > stmtEnd {
				bad = true // read after writes
				return
			}
			// R4: if inside statement j, must be inside the SetOwned chain itself (not a sibling RHS).
			if id.Pos() >= stmtPos && (id.Pos() < slotPos || id.End() > slotEnd) {
				bad = true
				return
			}
			parent := parents[len(parents)-1]
			if sel, ok := parent.(*ast.SelectorExpr); ok && sel.X == id {
				fields++
				return
			}
			if a, ok := parent.(*ast.AssignStmt); ok && len(a.Lhs) == 1 && len(a.Rhs) == 1 && types.ExprString(a.Lhs[0]) == "_" && a.Rhs[0] == id {
				blanks++
				return
			}
			bad = true
		})
		if bad || uses != fields+blanks {
			return nil, nil, false
		}
	}
	for _, got := range reads {
		got.call.Fun.(*ast.SelectorExpr).Sel = ident("Ref")
	}
	// OPT-C4: when an element was already fetched via `x := list.Ref(k)` for the exact same
	// unmodified index `l.at`, write `x.Field = v` directly instead of calling `list.Slot(k)`
	// a second time! (`Ref(k)` already bounds-checked and trapped if OOB, so `x != nil`.)
	var values, writes []ast.Stmt
	for _, l := range links {
		if len(l.changed) == 0 {
			continue
		}
		refName := ""
		for _, got := range reads {
			if r.same(got.index, l.at) {
				refName = got.name
				break
			}
		}
		if refName != "" {
			for _, kv := range l.changed {
				v := r.temp("v")
				values = append(values, define(v, kv.Value))
				writes = append(writes, storeAt(&ast.SelectorExpr{X: ident(refName), Sel: ident(types.ExprString(kv.Key))}, ident(v)))
			}
			continue
		}
		at := r.temp("at")
		var body []ast.Stmt
		for _, kv := range l.changed {
			v := r.temp("v")
			values = append(values, define(v, kv.Value))
			body = append(body, storeAt(&ast.SelectorExpr{X: ident(at), Sel: ident(types.ExprString(kv.Key))}, ident(v)))
		}
		writes = append(writes, slotted(list.Name, at, l.at, body))
	}
	return append(values, writes...), ident(list.Name), true
}

// updateByField does the same for `UpdateOwned(at, func(x T) T { return T{...} })`.
func (r *refiner) updateByField(list *ast.Ident, call *ast.CallExpr, shape *types.Struct) ([]ast.Stmt, *ast.Ident, bool) {
	fn, ok := call.Args[1].(*ast.FuncLit)
	if !ok || !steady(call.Args[0]) || len(fn.Type.Params.List) != 1 || len(fn.Type.Params.List[0].Names) != 1 {
		return nil, nil, false
	}
	param := fn.Type.Params.List[0].Names[0]
	var literal *ast.CompositeLit
	for _, s := range fn.Body.List {
		switch s := s.(type) {
		case *ast.ReturnStmt:
			if len(s.Results) == 1 {
				literal, _ = s.Results[0].(*ast.CompositeLit)
			}
		case *ast.AssignStmt:
			// R15: only allow pure `_ = param` discard, never side-effecting `_, a = f()` or `_ = sideEffect()`.
			if s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 ||
				types.ExprString(s.Lhs[0]) != "_" || r.object(s.Rhs[0]) != r.object(param) {
				return nil, nil, false
			}
		default:
			return nil, nil, false
		}
	}
	if literal == nil || len(literal.Elts) != shape.NumFields() {
		return nil, nil, false
	}
	// the parameter is read by its fields alone, and the list not at all
	bare := false
	selected := map[*ast.Ident]bool{}
	ast.Inspect(literal, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && r.object(id) == r.object(param) {
				selected[id] = true
			}
		case *ast.Ident:
			bare = bare || (r.object(param) != nil && r.object(x) == r.object(param) && !selected[x]) || r.object(x) == r.object(list)
		case *ast.FuncLit:
			bare = true
		}
		return true
	})
	if bare {
		return nil, nil, false
	}
	// R15: synthesize a valid variable name when the lambda parameter is `_`.
	slotName := param.Name
	if slotName == "_" {
		slotName = r.temp("at")
	}
	// R15: preserve the exact struct field type on temp declarations so untyped constants
	// (e.g. `Rec{A: 7}` where `A` is `rt.Int`) never infer `int` and fail typecheck.
	fieldTypes := map[string]types.Type{}
	for field := range shape.Fields() {
		fieldTypes[field.Name()] = field.Type()
	}
	defineTyped := func(name, fieldName string, val ast.Expr) ast.Stmt {
		if ft := fieldTypes[fieldName]; ft != nil {
			return &ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{
				Names:  []*ast.Ident{ident(name)},
				Type:   typeExpr(ft),
				Values: []ast.Expr{val},
			}}}}
		}
		return define(name, val)
	}
	var values, writes []ast.Stmt
	for _, e := range literal.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			return nil, nil, false
		}
		name := types.ExprString(kv.Key)
		if sel, ok := kv.Value.(*ast.SelectorExpr); ok && sel.Sel.Name == name {
			if x, ok := sel.X.(*ast.Ident); ok && r.object(param) != nil && r.object(x) == r.object(param) {
				continue
			}
		}
		v := r.temp("v")
		values = append(values, defineTyped(v, name, kv.Value))
		writes = append(writes, storeAt(&ast.SelectorExpr{X: ident(slotName), Sel: ident(name)}, ident(v)))
	}
	if len(writes) == 0 {
		return nil, ident(list.Name), true
	}
	return []ast.Stmt{slotted(list.Name, slotName, call.Args[0], append(values, writes...))}, ident(list.Name), true
}

// temp is a name no program can write.
func (r *refiner) temp(kind string) string {
	r.temps++
	return fmt.Sprintf("%s%d__f", kind, r.temps)
}

// same reports two indices that are one value: the same name, or the same constant.
func (r *refiner) same(a, b ast.Expr) bool {
	x, ok := a.(*ast.Ident)
	y, other := b.(*ast.Ident)
	if ok && other {
		return r.object(x) == r.object(y)
	}
	return types.ExprString(a) == types.ExprString(b)
}

// steady reports an index that reads the same wherever it is written again: a name or a number.
func steady(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Ident, *ast.BasicLit:
		return true
	case *ast.CallExpr: // `rt.Int(3)`
		return len(x.Args) == 1 && types.ExprString(x.Fun) == "rt.Int" && steady(x.Args[0])
	}
	return false
}

// elementStruct is the record a list holds, or nil if it holds something else.
func elementStruct(t types.Type) *types.Struct {
	if t == nil || !isList(t) {
		return nil
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Name() != "List" || named.TypeArgs().Len() != 1 {
		return nil
	}
	return record(named.TypeArgs().At(0))
}

// define and storeAt are `name := value` and `place = value`.
func define(name string, value ast.Expr) ast.Stmt {
	return &ast.AssignStmt{Lhs: []ast.Expr{ident(name)}, Tok: token.DEFINE, Rhs: []ast.Expr{value}}
}

func storeAt(place, value ast.Expr) ast.Stmt {
	return &ast.AssignStmt{Lhs: []ast.Expr{place}, Tok: token.ASSIGN, Rhs: []ast.Expr{value}}
}

// slotted is `if name := list.Slot(index); name != nil { body }`.
func slotted(list, name string, index ast.Expr, body []ast.Stmt) ast.Stmt {
	return &ast.IfStmt{
		Init: define(name, &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(list), Sel: ident("Slot")}, Args: []ast.Expr{index}}),
		Cond: &ast.BinaryExpr{X: ident(name), Op: token.NEQ, Y: ident("nil")},
		Body: &ast.BlockStmt{List: body},
	}
}
