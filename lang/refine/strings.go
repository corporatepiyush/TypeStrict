// Parser, string-builder, and chained-replacement Stage-2 optimizations:
//  1. `fastGrammar`: rewrites LL(1) `L.Token(k).Map(...)` / `.Then(L.Token(k2), ...)`
//     combinators that only inspect `Lexeme.Text` (or discard the `Lexeme` entirely)
//     into zero-position `rt.TokenMapText` / `rt.TokenConst` / `rt.TokenMapDiscard` /
//     `rt.TokenTextThenSkip` / `rt.ThenSkipToken` calls, skipping `position.advance`
//     line/column scans and `Lexeme` allocation on every token.
//  2. `replaceChains`: collapses nested `rt.Replace(rt.Replace(s, a1, b1), a2, b2)`
//     chains with constant patterns into a package-level immutable `*rt.ReplaceSeq`
//     (single-pass byte mask or shared-leading-byte SIMD bailout).
//  3. `sinkBuilders`: performs both local `rt.Builder` fusion (pre-sizing, flattening
//     inner string concats into direct `WriteByte`/`WriteString`/`WriteInt`/`WriteFloat`
//     calls, fusing `prefix + b.String() + suffix`) and interprocedural Destination-Passing
//     Style (`F__into(b__ *rt.Builder, ...)`), turning recursive tree serializers like JSON
//     and XML writers into single-buffer writers with zero intermediate node strings.
package refine

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// ---- 1. fastGrammar: skip position tracking when Lexeme position fields are unread ----

// fastGrammar lowers `L.Token(k).Map(...)` and `g.Then(L.Token(k), ...)` calls whose
// callbacks never read `Lexeme.At`, `Lexeme.Line`, `Lexeme.Column`, or `Lexeme.Kind`.
func (r *refiner) fastGrammar(file *ast.File) {
	var rewrite func(e ast.Expr) ast.Expr
	rewrite = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		walkExprChildren(e, rewrite)
		call, ok := e.(*ast.CallExpr)
		if !ok {
			return e
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return e
		}
		switch sel.Sel.Name {
		case "Map":
			if len(call.Args) != 1 {
				return e
			}
			lexerExpr, kindExpr, ok := r.matchTokenCall(sel.X)
			if !ok {
				return e
			}
			lit, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
			if !ok || lit.Type.Params == nil || len(lit.Type.Params.List) != 1 || len(lit.Type.Params.List[0].Names) != 1 {
				return e
			}
			paramId := lit.Type.Params.List[0].Names[0]
			paramObj := r.info.Defs[paramId]
			mode, textSels := classifyLexemeUses(r.info, lit.Body, paramId.Name, paramObj)
			switch mode {
			case lexemeUnused:
				// If the body is `return <pure value with no captures>`, use TokenConst.
				if expr, isConst := r.pureConstReturn(lit); isConst {
					r.counts["fast-grammar"]++
					return &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("TokenConst")},
						Args: []ast.Expr{lexerExpr, kindExpr, expr},
					}
				}
				r.counts["fast-grammar"]++
				lit.Type.Params.List = nil
				return &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("TokenMapDiscard")},
					Args: []ast.Expr{lexerExpr, kindExpr, lit},
				}
			case lexemeTextOnly:
				r.counts["fast-grammar"]++
				r.temps++
				sName := "tok__" + strconv.Itoa(r.temps)
				replaceLexemeTextSels(lit.Body, textSels, sName)
				lit.Type.Params.List = []*ast.Field{{
					Names: []*ast.Ident{ident(sName)},
					Type:  ident("string"),
				}}
				return &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("TokenMapText")},
					Args: []ast.Expr{lexerExpr, kindExpr, lit},
				}
			}

		case "Then":
			if len(call.Args) != 2 {
				return e
			}
			lex2, kind2, ok2 := r.matchTokenCall(call.Args[0])
			if !ok2 {
				return e
			}
			lit, ok := ast.Unparen(call.Args[1]).(*ast.FuncLit)
			if !ok || lit.Type.Params == nil {
				return e
			}
			p1, p2, okP := twoFuncParams(lit.Type.Params)
			if !okP {
				return e
			}
			mode2, _ := classifyLexemeUses(r.info, lit.Body, p2.Name, r.info.Defs[p2])
			if mode2 != lexemeUnused {
				return e
			}
			// Check if receiver is also `L.Token(k1)` on the same lexer with only `.Text` used.
			if lex1, kind1, ok1 := r.matchTokenCall(sel.X); ok1 && sameSimpleIdent(lex1, lex2, r.info) {
				mode1, textSels1 := classifyLexemeUses(r.info, lit.Body, p1.Name, r.info.Defs[p1])
				if mode1 == lexemeTextOnly {
					r.counts["fast-grammar"]++
					r.temps++
					sName := "tok__" + strconv.Itoa(r.temps)
					replaceLexemeTextSels(lit.Body, textSels1, sName)
					lit.Type.Params.List = []*ast.Field{{
						Names: []*ast.Ident{ident(sName)},
						Type:  ident("string"),
					}}
					return &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("TokenTextThenSkip")},
						Args: []ast.Expr{lex1, kind1, kind2, lit},
					}
				}
			}
			// General case: `g.Then(L.Token(k2), func(a A, _ Lexeme) C { ... })` -> `rt.ThenSkipToken(g, L, k2, func(a A) C { ... })`
			r.counts["fast-grammar"]++
			lit.Type.Params.List = []*ast.Field{{
				Names: []*ast.Ident{ident(p1.Name)},
				Type:  firstParamType(lit.Type.Params),
			}}
			return &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("ThenSkipToken")},
				Args: []ast.Expr{sel.X, lex2, kind2, lit},
			}
		}
		return e
	}
	for _, decl := range file.Decls {
		rewriteNodeExprs(decl, rewrite)
	}
}

type lexemeUseMode int

const (
	lexemeFull lexemeUseMode = iota
	lexemeUnused
	lexemeTextOnly
)

func (r *refiner) matchTokenCall(e ast.Expr) (lexerExpr, kindExpr ast.Expr, ok bool) {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return nil, nil, false
	}
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Token" || !library(r.info.TypeOf(sel.X), "Lexer") {
		return nil, nil, false
	}
	return sel.X, c.Args[0], true
}

func sameSimpleIdent(a, b ast.Expr, info *types.Info) bool {
	ia, okA := ast.Unparen(a).(*ast.Ident)
	ib, okB := ast.Unparen(b).(*ast.Ident)
	if !okA || !okB {
		return false
	}
	oa, ob := info.Uses[ia], info.Uses[ib]
	return oa != nil && oa == ob
}

func twoFuncParams(params *ast.FieldList) (p1, p2 *ast.Ident, ok bool) {
	var ids []*ast.Ident
	for _, f := range params.List {
		for _, n := range f.Names {
			ids = append(ids, n)
		}
	}
	if len(ids) != 2 {
		return nil, nil, false
	}
	return ids[0], ids[1], true
}

func firstParamType(params *ast.FieldList) ast.Expr {
	return params.List[0].Type
}

// classifyLexemeUses inspects all uses of paramObj in body:
//   - lexemeUnused: `_` or never referenced
//   - lexemeTextOnly: every reference is `param.Text` (never At/Line/Column/Kind or whole struct)
//   - lexemeFull: anything else
func classifyLexemeUses(info *types.Info, body *ast.BlockStmt, name string, obj types.Object) (lexemeUseMode, map[*ast.SelectorExpr]bool) {
	if name == "_" || obj == nil {
		return lexemeUnused, nil
	}
	textSels := map[*ast.SelectorExpr]bool{}
	uses := 0
	full := false
	walk(body, func(n ast.Node, parents []ast.Node) {
		id, ok := n.(*ast.Ident)
		if !ok || info.Uses[id] != obj {
			return
		}
		uses++
		if len(parents) > 0 {
			if sel, ok := parents[len(parents)-1].(*ast.SelectorExpr); ok && sel.X == id && sel.Sel.Name == "Text" {
				textSels[sel] = true
				return
			}
		}
		full = true
	})
	if full {
		return lexemeFull, nil
	}
	if uses == 0 {
		return lexemeUnused, nil
	}
	return lexemeTextOnly, textSels
}

func replaceLexemeTextSels(body *ast.BlockStmt, sels map[*ast.SelectorExpr]bool, repName string) {
	var rw func(e ast.Expr) ast.Expr
	rw = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		if sel, ok := e.(*ast.SelectorExpr); ok && sels[sel] {
			return ident(repName)
		}
		walkExprChildren(e, rw)
		return e
	}
	rewriteNodeExprs(body, rw)
}

// pureConstReturn reports whether lit is `func(...) T { return <constant/struct-literal> }`
// safe to hoist out of the callback and evaluate once when constructing the Grammar.
func (r *refiner) pureConstReturn(lit *ast.FuncLit) (ast.Expr, bool) {
	if lit.Body == nil || len(lit.Body.List) != 1 {
		return nil, false
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, false
	}
	expr := ret.Results[0]
	if !r.isConstGrammarValue(expr) {
		return nil, false
	}
	return expr, true
}

func (r *refiner) isConstGrammarValue(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		o := r.info.Uses[x]
		if o == nil {
			return false
		}
		_, isConst := o.(*types.Const)
		return isConst || o.Name() == "true" || o.Name() == "false"
	case *ast.UnaryExpr:
		return (x.Op == token.SUB || x.Op == token.ADD || x.Op == token.NOT) && r.isConstGrammarValue(x.X)
	case *ast.CompositeLit:
		// Only immutable struct literals with constant fields (e.g. m1__Json__bool{Value: true}, m1__Json__nul{}).
		if _, ok := r.info.TypeOf(x).Underlying().(*types.Struct); !ok {
			return false
		}
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				if !r.isConstGrammarValue(kv.Value) {
					return false
				}
			} else if !r.isConstGrammarValue(el) {
				return false
			}
		}
		return true
	}
	return false
}

// ---- 2. replaceChains: collapse nested constant rt.Replace calls into *rt.ReplaceSeq ----

// replaceChains finds chains of >= 2 nested `rt.Replace(rt.Replace(s, a1, b1), a2, b2)`
// with constant string patterns, hoists one package-level immutable `*rt.ReplaceSeq` per
// distinct chain, and replaces each chain with `repl__N.Apply(s)`.
func (r *refiner) replaceChains(file *ast.File) {
	byKey := map[string]string{}
	var newDecls []ast.Decl

	var rewrite func(e ast.Expr) ast.Expr
	rewrite = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		// Match outermost chain before recursing into its base expression (NOT inner Replace calls).
		if base, pairs, ok := r.matchReplaceChain(e); ok && len(pairs) >= 2 {
			base = rewrite(base)
			var kb strings.Builder
			for _, p := range pairs {
				kb.WriteString(strconv.Quote(p[0]))
				kb.WriteByte('\x00')
				kb.WriteString(strconv.Quote(p[1]))
				kb.WriteByte('\x01')
			}
			key := kb.String()
			varName, exists := byKey[key]
			if !exists {
				r.temps++
				varName = "repl__" + strconv.Itoa(r.temps)
				byKey[key] = varName
				elts := make([]ast.Expr, len(pairs))
				for i, p := range pairs {
					elts[i] = &ast.CompositeLit{
						Elts: []ast.Expr{
							&ast.KeyValueExpr{Key: ident("From"), Value: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(p[0])}},
							&ast.KeyValueExpr{Key: ident("To"), Value: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(p[1])}},
						},
					}
				}
				pairSlice := &ast.CompositeLit{
					Type: &ast.ArrayType{Elt: &ast.SelectorExpr{X: ident("rt"), Sel: ident("ReplacePair")}},
					Elts: elts,
				}
				newDecls = append(newDecls, &ast.GenDecl{
					Tok: token.VAR,
					Specs: []ast.Spec{&ast.ValueSpec{
						Names: []*ast.Ident{ident(varName)},
						Values: []ast.Expr{&ast.CallExpr{
							Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("NewReplaceSeq")},
							Args: []ast.Expr{pairSlice},
						}},
					}},
				})
			}
			r.counts["replace-chains"]++
			return &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ident(varName), Sel: ident("Apply")},
				Args: []ast.Expr{base},
			}
		}
		walkExprChildren(e, rewrite)
		return e
	}

	for _, decl := range file.Decls {
		rewriteNodeExprs(decl, rewrite)
	}
	if len(newDecls) > 0 {
		// Insert hoisted immutable replacers right after imports.
		insertAt := 0
		for insertAt < len(file.Decls) {
			if gen, ok := file.Decls[insertAt].(*ast.GenDecl); ok && gen.Tok == token.IMPORT {
				insertAt++
				continue
			}
			break
		}
		file.Decls = slices.Insert(file.Decls, insertAt, newDecls...)
	}
}

func (r *refiner) matchReplaceChain(e ast.Expr) (ast.Expr, [][2]string, bool) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(call.Args) != 3 {
		return nil, nil, false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Replace" {
		return nil, nil, false
	}
	pkg, ok := r.object(sel.X).(*types.PkgName)
	if !ok || pkg.Imported().Path() != "lang/rt" {
		return nil, nil, false
	}
	from, okF := r.stringConst(call.Args[1])
	to, okT := r.stringConst(call.Args[2])
	if !okF || !okT {
		return nil, nil, false
	}
	if base, inner, ok := r.matchReplaceChain(call.Args[0]); ok {
		return base, append(inner, [2]string{from, to}), true
	}
	return call.Args[0], [][2]string{{from, to}}, true
}

func (r *refiner) stringConst(e ast.Expr) (string, bool) {
	tv, ok := r.info.Types[ast.Unparen(e)]
	if ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value), true
	}
	if lit, ok := ast.Unparen(e).(*ast.BasicLit); ok && lit.Kind == token.STRING {
		s, err := strconv.Unquote(lit.Value)
		return s, err == nil
	}
	return "", false
}

// ---- 3. sinkBuilders: local rt.Builder fusion + recursive Destination-Passing Style ----

// sinkBuilders performs two complementary string-builder optimizations:
//  1. Interprocedural Destination-Passing Style (`F__into(b__ *rt.Builder, ...)`):
//     For recursive pure string-building functions (e.g. JSON/XML serializers) and their
//     direct string-returning helpers, generates a `*rt.Builder` sink variant that streams
//     every node, separator, attribute, quoted string, and escaped text directly into one
//     root buffer without constructing intermediate child strings or nested builders.
//  2. Local `rt.Builder` fusion (across all functions):
//     Pre-sizes builders before slice-range loops, flattens inner string concatenations
//     inside `b.Join(sep, a + b + c)` into direct `Sep`/`WriteByte`/`WriteString`/`WriteInt`/
//     `WriteFloat`/`WriteTo` calls, and fuses `prefix + b.String() + suffix` wrappers directly
//     into `b`.
func (r *refiner) sinkBuilders(file *ast.File) {
	// Index all non-generic top-level functions returning a single `string`.
	strFuncs := map[types.Object]*ast.FuncDecl{}
	byName := map[string]*ast.FuncDecl{}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || fn.Type.TypeParams != nil {
			continue
		}
		if fn.Name.Name == "main" || fn.Name.Name == "init" || strings.HasSuffix(fn.Name.Name, "__into") {
			continue
		}
		if fn.Type.Results == nil || len(fn.Type.Results.List) != 1 || len(fn.Type.Results.List[0].Names) != 0 {
			continue
		}
		obj := r.info.Defs[fn.Name]
		if obj == nil {
			continue
		}
		sig, ok := obj.Type().(*types.Signature)
		if !ok || sig.Results().Len() != 1 {
			continue
		}
		if b, ok := sig.Results().At(0).Type().(*types.Basic); !ok || b.Kind() != types.String {
			continue
		}
		// Require named parameters so wrapper can forward them directly.
		allNamed := true
		for _, f := range fn.Type.Params.List {
			if len(f.Names) == 0 {
				allNamed = false
				break
			}
			for _, n := range f.Names {
				if n.Name == "_" {
					allNamed = false
					break
				}
			}
		}
		if !allNamed || hasGotoOrDefer(fn.Body) {
			continue
		}
		strFuncs[obj] = fn
		byName[fn.Name.Name] = fn
	}

	// Step A: Find recursive string-building functions (call themselves directly inside
	// a rt.Builder loop or a string `+` return expression).
	recursive := map[types.Object]bool{}
	for obj, fn := range strFuncs {
		if r.isRecursiveStringBuilder(obj, fn) {
			recursive[obj] = true
		}
	}

	// Step B: Pull in direct pure helper string functions called by recursive builders
	// (e.g. `m1__quoted` called inside `m1__write`, or helper writers). Keep helper's
	// original body intact so standalone callers don't pay builder overhead.
	candidates := map[types.Object]*ast.FuncDecl{}
	for obj := range recursive {
		candidates[obj] = strFuncs[obj]
	}
	for obj := range recursive {
		fn := strFuncs[obj]
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			callee := r.object(c.Fun)
			if callee != nil && callee != obj && strFuncs[callee] != nil && candidates[callee] == nil {
				if !hasNameConflict(strFuncs[callee], "b__") {
					candidates[callee] = strFuncs[callee]
				}
			}
			return true
		})
	}

	// Generate `<F>__into(b__ *rt.Builder, ...)` for every candidate.
	var generated []ast.Decl
	candByObj := map[types.Object]string{}
	for obj, fn := range candidates {
		if !hasNameConflict(fn, "b__") {
			candByObj[obj] = fn.Name.Name + "__into"
		}
	}
	for obj, fn := range candidates {
		intoName, ok := candByObj[obj]
		if !ok {
			continue
		}
		intoDecl := r.buildIntoFunc(fn, intoName, candByObj)
		if intoDecl == nil {
			continue
		}
		generated = append(generated, intoDecl)
		r.counts["sink-builders"]++
		// Replace the original body ONLY for recursive builders (so entry point allocates
		// one single rt.Builder and streams the whole tree into it).
		if recursive[obj] {
			var fwdArgs []ast.Expr
			fwdArgs = append(fwdArgs, &ast.UnaryExpr{Op: token.AND, X: ident("b__")})
			for _, field := range fn.Type.Params.List {
				for _, name := range field.Names {
					fwdArgs = append(fwdArgs, ident(name.Name))
				}
			}
			fn.Body = &ast.BlockStmt{
				List: []ast.Stmt{
					&ast.DeclStmt{Decl: &ast.GenDecl{
						Tok: token.VAR,
						Specs: []ast.Spec{&ast.ValueSpec{
							Names: []*ast.Ident{ident("b__")},
							Type:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")},
						}},
					}},
					&ast.ExprStmt{X: &ast.CallExpr{Fun: ident(intoName), Args: fwdArgs}},
					&ast.ReturnStmt{Results: []ast.Expr{call("b__", "String")}},
				},
			}
		}
	}

	if len(generated) > 0 {
		file.Decls = append(file.Decls, generated...)
	}

	// Step C: Run local rt.Builder fusion across all functions (including non-recursive
	// functions and any residual local builders like XML attributes).
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		// Skip freshly synthesized __into functions (already optimized directly into b__,
		// and their AST nodes aren't in r.info yet).
		if strings.HasSuffix(fn.Name.Name, "__into") {
			continue
		}
		r.fuseLocalBuilders(fn.Body, candByObj)
	}
}

func hasGotoOrDefer(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.DeferStmt:
			found = true
			return false
		case *ast.BranchStmt:
			if b := n.(*ast.BranchStmt); b.Tok == token.GOTO {
				found = true
				return false
			}
		}
		return !found
	})
	return found
}

func hasNameConflict(fn *ast.FuncDecl, name string) bool {
	conflict := false
	ast.Inspect(fn, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			conflict = true
			return false
		}
		return !conflict
	})
	return conflict
}

// isRecursiveStringBuilder reports whether fn calls itself inside a `rt.Builder` loop or
// string concatenation, making it a strong candidate for destination-passing specialization.
func (r *refiner) isRecursiveStringBuilder(fnObj types.Object, fn *ast.FuncDecl) bool {
	hasBuilder := false
	callsSelf := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if r.object(x.Fun) == fnObj {
				callsSelf = true
			}
			if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
				if sel.Sel.Name == "Join" && library(r.info.TypeOf(sel.X), "Builder") {
					hasBuilder = true
				}
			}
		}
		return true
	})
	if !callsSelf {
		return false
	}
	if hasBuilder {
		return true
	}
	// Also accept direct recursive string concat (e.g. `return "(" + f(a) + "+" + f(b) + ")"`).
	concatRec := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if ret, ok := n.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
			if bin, ok := ast.Unparen(ret.Results[0]).(*ast.BinaryExpr); ok && bin.Op == token.ADD {
				ast.Inspect(bin, func(m ast.Node) bool {
					if c, ok := m.(*ast.CallExpr); ok && r.object(c.Fun) == fnObj {
						concatRec = true
						return false
					}
					return !concatRec
				})
			}
		}
		return !concatRec
	})
	return concatRec
}

// buildIntoFunc creates `func <intoName>(b__ *rt.Builder, <params...>)` by cloning fn's body
// and rewriting every `return` (and any immediately preceding local `rt.Builder` pipeline) to
// write directly into `b__`.
func (r *refiner) buildIntoFunc(fn *ast.FuncDecl, intoName string, cands map[types.Object]string) *ast.FuncDecl {
	bParam := &ast.Field{
		Names: []*ast.Ident{ident("b__")},
		Type:  &ast.StarExpr{X: &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")}},
	}
	params := make([]*ast.Field, 0, len(fn.Type.Params.List)+1)
	params = append(params, bParam)
	for _, f := range fn.Type.Params.List {
		cp := &ast.Field{Type: cloneExprPlain(f.Type)}
		for _, n := range f.Names {
			cp.Names = append(cp.Names, ident(n.Name))
		}
		params = append(params, cp)
	}
	body := r.cloneBlockInto(fn.Body, ident("b__"), cands)
	return &ast.FuncDecl{
		Name: ident(intoName),
		Type: &ast.FuncType{Params: &ast.FieldList{List: params}},
		Body: body,
	}
}

// cloneBlockInto clones a block statement while converting every `return expr` (and any
// local `rt.Builder` pipeline directly feeding that return) into writes into `dst` (`*rt.Builder`).
func (r *refiner) cloneBlockInto(block *ast.BlockStmt, dst ast.Expr, cands map[types.Object]string) *ast.BlockStmt {
	return &ast.BlockStmt{List: r.cloneStmtsInto(block.List, dst, cands)}
}

func (r *refiner) cloneStmtsInto(stmts []ast.Stmt, dst ast.Expr, cands map[types.Object]string) []ast.Stmt {
	out := make([]ast.Stmt, 0, len(stmts))
	for i := 0; i < len(stmts); i++ {
		// Pattern 1: local rt.Builder immediately feeding a `return` (with optional prefix/suffix).
		//   [sepVar := sepExpr]        (optional)
		//   var bVar rt.Builder
		//   { ... loop with bVar.Join(sep, elem) ... }
		//   resVar := bVar.String()
		//   return <prefix> + resVar + <suffix>
		if consumed, emitted := r.tryStreamBuilderReturn(stmts[i:], dst, cands); consumed > 0 {
			out = append(out, emitted...)
			i += consumed - 1
			continue
		}

		// Pattern 2: local rt.Builder NOT immediately returned (e.g. `xmldoc` attributes `t12`
		// used across an `if/else` return): still optimize its inner Join writes + pre-size!
		if consumed, emitted := r.tryCloneLocalBuilder(stmts[i:], cands); consumed > 0 {
			out = append(out, emitted...)
			i += consumed - 1
			continue
		}

		switch s := stmts[i].(type) {
		case *ast.ReturnStmt:
			if len(s.Results) == 1 {
				out = append(out, r.emitInto(dst, s.Results[0], cands)...)
			}
			out = append(out, &ast.ReturnStmt{})
		case *ast.IfStmt:
			cp := &ast.IfStmt{
				Init: r.cloneSimpleStmt(s.Init),
				Cond: cloneExprPlain(s.Cond),
				Body: r.cloneBlockInto(s.Body, dst, cands),
			}
			if s.Else != nil {
				switch e := s.Else.(type) {
				case *ast.BlockStmt:
					cp.Else = r.cloneBlockInto(e, dst, cands)
				case *ast.IfStmt:
					cp.Else = r.cloneStmtsInto([]ast.Stmt{e}, dst, cands)[0]
				}
			}
			out = append(out, cp)
		case *ast.TypeSwitchStmt:
			cases := make([]ast.Stmt, len(s.Body.List))
			for j, c := range s.Body.List {
				cc := c.(*ast.CaseClause)
				var list []ast.Expr
				for _, t := range cc.List {
					list = append(list, cloneExprPlain(t))
				}
				cases[j] = &ast.CaseClause{
					List: list,
					Body: r.cloneStmtsInto(cc.Body, dst, cands),
				}
			}
			out = append(out, &ast.TypeSwitchStmt{
				Init:   r.cloneSimpleStmt(s.Init),
				Assign: r.cloneSimpleStmt(s.Assign),
				Body:   &ast.BlockStmt{List: cases},
			})
		case *ast.SwitchStmt:
			cases := make([]ast.Stmt, len(s.Body.List))
			for j, c := range s.Body.List {
				cc := c.(*ast.CaseClause)
				var list []ast.Expr
				for _, t := range cc.List {
					list = append(list, cloneExprPlain(t))
				}
				cases[j] = &ast.CaseClause{
					List: list,
					Body: r.cloneStmtsInto(cc.Body, dst, cands),
				}
			}
			out = append(out, &ast.SwitchStmt{
				Init: r.cloneSimpleStmt(s.Init),
				Tag:  cloneExprPlain(s.Tag),
				Body: &ast.BlockStmt{List: cases},
			})
		case *ast.BlockStmt:
			out = append(out, r.cloneBlockInto(s, dst, cands))
		case *ast.LabeledStmt:
			inner := r.cloneStmtsInto([]ast.Stmt{s.Stmt}, dst, cands)
			if len(inner) == 1 {
				out = append(out, &ast.LabeledStmt{Label: ident(s.Label.Name), Stmt: inner[0]})
			} else {
				out = append(out, &ast.LabeledStmt{Label: ident(s.Label.Name), Stmt: &ast.BlockStmt{List: inner}})
			}
		case *ast.ForStmt:
			out = append(out, &ast.ForStmt{
				Init: r.cloneSimpleStmt(s.Init),
				Cond: cloneExprPlain(s.Cond),
				Post: r.cloneSimpleStmt(s.Post),
				Body: r.cloneBlockInto(s.Body, dst, cands),
			})
		case *ast.RangeStmt:
			out = append(out, &ast.RangeStmt{
				Key:   cloneExprPlain(s.Key),
				Value: cloneExprPlain(s.Value),
				Tok:   s.Tok,
				X:     cloneExprPlain(s.X),
				Body:  r.cloneBlockInto(s.Body, dst, cands),
			})
		default:
			out = append(out, r.cloneSimpleStmt(s))
		}
	}
	return out
}

// builderSeq captures Stage 1's standard fused `join` block shape:
//
//	[sepVar := sepExpr]           (hasSep == true)
//	var bVar rt.Builder
//	{ ... loop calling bVar.Join(sep, elem) ... }
//	resVar := bVar.String()
type builderSeq struct {
	consumed   int // number of statements up to and including `resVar := bVar.String()`
	sepStmt    *ast.AssignStmt
	sepVar     string
	sepConst   string
	hasConstSp bool
	bVar       string
	bObj       types.Object
	loopBlock  *ast.BlockStmt
	resVar     string
	resObj     types.Object
}

func (r *refiner) matchBuilderSeq(stmts []ast.Stmt) (builderSeq, bool) {
	var seq builderSeq
	idx := 0
	// Optional `t14 := ","` separator definition immediately before `var t13__b rt.Builder`.
	if idx < len(stmts) {
		if a, ok := stmts[idx].(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
			if id, ok := a.Lhs[0].(*ast.Ident); ok {
				if idx+1 < len(stmts) && isBuilderVarDecl(stmts[idx+1], r.info) {
					seq.sepStmt = a
					seq.sepVar = id.Name
					if s, okS := r.stringConst(a.Rhs[0]); okS {
						seq.sepConst = s
						seq.hasConstSp = true
					}
					idx++
				}
			}
		}
	}
	if idx+2 >= len(stmts) {
		return builderSeq{}, false
	}
	bName, bObj, ok := matchBuilderVarDecl(stmts[idx], r.info)
	if !ok {
		return builderSeq{}, false
	}
	block, ok := stmts[idx+1].(*ast.BlockStmt)
	if !ok {
		return builderSeq{}, false
	}
	resAssign, ok := stmts[idx+2].(*ast.AssignStmt)
	if !ok || resAssign.Tok != token.DEFINE || len(resAssign.Lhs) != 1 || len(resAssign.Rhs) != 1 {
		return builderSeq{}, false
	}
	resId, ok := resAssign.Lhs[0].(*ast.Ident)
	if !ok {
		return builderSeq{}, false
	}
	callExpr, ok := ast.Unparen(resAssign.Rhs[0]).(*ast.CallExpr)
	if !ok || len(callExpr.Args) != 0 {
		return builderSeq{}, false
	}
	sel, ok := ast.Unparen(callExpr.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "String" || r.object(sel.X) != bObj {
		return builderSeq{}, false
	}
	seq.consumed = idx + 3
	seq.bVar = bName
	seq.bObj = bObj
	seq.loopBlock = block
	seq.resVar = resId.Name
	seq.resObj = r.info.Defs[resId]
	return seq, true
}

func isBuilderVarDecl(s ast.Stmt, info *types.Info) bool {
	_, _, ok := matchBuilderVarDecl(s, info)
	return ok
}

func matchBuilderVarDecl(s ast.Stmt, info *types.Info) (string, types.Object, bool) {
	decl, ok := s.(*ast.DeclStmt)
	if !ok {
		return "", nil, false
	}
	gen, ok := decl.Decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return "", nil, false
	}
	vs, ok := gen.Specs[0].(*ast.ValueSpec)
	if !ok || len(vs.Names) != 1 || len(vs.Values) != 0 {
		return "", nil, false
	}
	obj := info.Defs[vs.Names[0]]
	if obj == nil || !library(obj.Type(), "Builder") {
		return "", nil, false
	}
	return vs.Names[0].Name, obj, true
}

// tryStreamBuilderReturn matches a local `rt.Builder` sequence immediately followed by
// `return <prefix> + resVar + <suffix>` and streams the entire loop directly into `dst`
// without allocating a nested `rt.Builder` or copying the result string!
func (r *refiner) tryStreamBuilderReturn(stmts []ast.Stmt, dst ast.Expr, cands map[types.Object]string) (int, []ast.Stmt) {
	seq, ok := r.matchBuilderSeq(stmts)
	if !ok || seq.consumed >= len(stmts) {
		return 0, nil
	}
	ret, ok := stmts[seq.consumed].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return 0, nil
	}
	// Flatten the return expression's `+` chain and verify `resObj` appears exactly once.
	parts := flattenAddParts(ret.Results[0])
	resIdx := -1
	resUses := 0
	for i, p := range parts {
		if r.object(p) == seq.resObj {
			resIdx = i
			resUses++
		} else if r.uses(p, seq.resObj) {
			return 0, nil
		}
	}
	if resUses != 1 {
		return 0, nil
	}
	// Verify prefix expressions (before resVar) are pure so evaluating them before the loop
	// preserves exact evaluation & trap ordering.
	for _, p := range parts[:resIdx] {
		if !r.isPureSideEffectFree(p) {
			return 0, nil
		}
	}
	// Verify loopBlock ONLY uses seq.bObj in `b.Join(sep, x)` or `b.JoinInt(sep, n)` calls.
	if !r.onlyBuilderJoins(seq.loopBlock, seq.bObj) {
		return 0, nil
	}

	var out []ast.Stmt
	// 1. Emit separator var if not a constant (constant separators are written inline).
	if seq.sepStmt != nil && !seq.hasConstSp {
		out = append(out, r.cloneSimpleStmt(seq.sepStmt))
	}
	// 2. Emit prefix directly into dst.
	for _, p := range parts[:resIdx] {
		out = append(out, r.emitInto(dst, p, cands)...)
	}
	// 3. Emit loop block rewritten to stream directly into dst (with a local `first__N` flag
	//    only when the separator may be non-empty).
	needSep := !(seq.hasConstSp && seq.sepConst == "")
	firstVar := ""
	if needSep {
		r.temps++
		firstVar = "first__" + strconv.Itoa(r.temps)
		out = append(out, &ast.AssignStmt{
			Lhs: []ast.Expr{ident(firstVar)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{ident("true")},
		})
	}
	out = append(out, r.rewriteBuilderBlock(seq.loopBlock, seq.bObj, dst, firstVar, seq.sepVar, seq.sepConst, seq.hasConstSp, cands))
	// 4. Emit suffix directly into dst.
	for _, p := range parts[resIdx+1:] {
		out = append(out, r.emitInto(dst, p, cands)...)
	}
	out = append(out, &ast.ReturnStmt{})
	return seq.consumed + 1, out
}

// tryCloneLocalBuilder optimizes a local `rt.Builder` inside an `__into` function that is
// NOT directly returned (for example, `xmldoc`'s `t12` attributes string used in both arms
// of an `if`/`else`), flattening its inner `Join` writes and pre-sizing it.
func (r *refiner) tryCloneLocalBuilder(stmts []ast.Stmt, cands map[types.Object]string) (int, []ast.Stmt) {
	seq, ok := r.matchBuilderSeq(stmts)
	if !ok || !r.onlyBuilderJoins(seq.loopBlock, seq.bObj) {
		return 0, nil
	}
	var out []ast.Stmt
	if seq.sepStmt != nil && !seq.hasConstSp {
		out = append(out, r.cloneSimpleStmt(seq.sepStmt))
	}
	out = append(out, &ast.DeclStmt{Decl: &ast.GenDecl{
		Tok: token.VAR,
		Specs: []ast.Spec{&ast.ValueSpec{
			Names: []*ast.Ident{ident(seq.bVar)},
			Type:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")},
		}},
	}})
	dst := &ast.UnaryExpr{Op: token.AND, X: ident(seq.bVar)}
	needSep := !(seq.hasConstSp && seq.sepConst == "")
	firstVar := ""
	if needSep {
		r.temps++
		firstVar = "first__" + strconv.Itoa(r.temps)
		out = append(out, &ast.AssignStmt{
			Lhs: []ast.Expr{ident(firstVar)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{ident("true")},
		})
	}
	out = append(out, r.rewriteBuilderBlock(seq.loopBlock, seq.bObj, dst, firstVar, seq.sepVar, seq.sepConst, seq.hasConstSp, cands))
	out = append(out, &ast.AssignStmt{
		Lhs: []ast.Expr{ident(seq.resVar)},
		Tok: token.DEFINE,
		Rhs: []ast.Expr{call(seq.bVar, "String")},
	})
	return seq.consumed, out
}

// fuseLocalBuilders optimizes local `rt.Builder` pipelines inside regular functions (not
// `__into` companions): fuses `prefix + b.String() + suffix`, flattens `b.Join(sep, a+b)`,
// and pre-sizes `b.Grow(...)` before range loops.
func (r *refiner) fuseLocalBuilders(body *ast.BlockStmt, cands map[types.Object]string) {
	eachListIn(body, func(list []ast.Stmt) []ast.Stmt {
		for i := 0; i < len(list); i++ {
			seq, ok := r.matchBuilderSeq(list[i:])
			if !ok || !r.onlyBuilderJoins(seq.loopBlock, seq.bObj) {
				continue
			}
			// Check whether the statement immediately after `resVar := bVar.String()` is
			// `return <prefix> + resVar + <suffix>` so prefix/suffix can go directly into bVar.
			var prefixParts, suffixParts []ast.Expr
			wrapReturn := false
			if seq.consumed < len(list) {
				if ret, isRet := list[i+seq.consumed].(*ast.ReturnStmt); isRet && len(ret.Results) == 1 {
					parts := flattenAddParts(ret.Results[0])
					resIdx, resUses := -1, 0
					otherUse := false
					for pi, p := range parts {
						if r.object(p) == seq.resObj {
							resIdx = pi
							resUses++
						} else if r.uses(p, seq.resObj) {
							otherUse = true
						}
					}
					if resUses == 1 && !otherUse && len(parts) > 1 {
						allPure := true
						for _, p := range parts[:resIdx] {
							if !r.isPureSideEffectFree(p) {
								allPure = false
								break
							}
						}
						if allPure {
							prefixParts = parts[:resIdx]
							suffixParts = parts[resIdx+1:]
							wrapReturn = true
						}
					}
				}
			}
			// Only rewrite if we actually improve something (wrapReturn, inner concat/helper/replace,
			// empty separator, or pre-sizing).
			if !wrapReturn && !r.builderWorthRewriting(seq.loopBlock, seq.bObj, seq.hasConstSp && seq.sepConst == "", cands) {
				continue
			}
			var out []ast.Stmt
			if seq.sepStmt != nil && !seq.hasConstSp {
				out = append(out, r.cloneSimpleStmt(seq.sepStmt))
			}
			out = append(out, &ast.DeclStmt{Decl: &ast.GenDecl{
				Tok: token.VAR,
				Specs: []ast.Spec{&ast.ValueSpec{
					Names: []*ast.Ident{ident(seq.bVar)},
					Type:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")},
				}},
			}})
			dst := &ast.UnaryExpr{Op: token.AND, X: ident(seq.bVar)}
			for _, p := range prefixParts {
				out = append(out, r.emitInto(dst, p, cands)...)
			}
			needSep := !(seq.hasConstSp && seq.sepConst == "")
			firstVar := ""
			if needSep {
				r.temps++
				firstVar = "first__" + strconv.Itoa(r.temps)
				out = append(out, &ast.AssignStmt{
					Lhs: []ast.Expr{ident(firstVar)},
					Tok: token.DEFINE,
					Rhs: []ast.Expr{ident("true")},
				})
			}
			out = append(out, r.rewriteBuilderBlock(seq.loopBlock, seq.bObj, dst, firstVar, seq.sepVar, seq.sepConst, seq.hasConstSp, cands))
			if wrapReturn {
				for _, p := range suffixParts {
					out = append(out, r.emitInto(dst, p, cands)...)
				}
				out = append(out, &ast.ReturnStmt{Results: []ast.Expr{call(seq.bVar, "String")}})
				list = slices.Replace(list, i, i+seq.consumed+1, out...)
				i += len(out) - 1
			} else {
				out = append(out, &ast.AssignStmt{
					Lhs: []ast.Expr{ident(seq.resVar)},
					Tok: token.DEFINE,
					Rhs: []ast.Expr{call(seq.bVar, "String")},
				})
				list = slices.Replace(list, i, i+seq.consumed, out...)
				i += len(out) - 1
			}
			r.counts["sink-builders"]++
		}
		return list
	})
}

func (r *refiner) builderWorthRewriting(block *ast.BlockStmt, bObj types.Object, emptySep bool, cands map[types.Object]string) bool {
	if emptySep {
		return true
	}
	worth := false
	ast.Inspect(block, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.RangeStmt:
			if sel, ok := ast.Unparen(x.X).(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" {
				worth = true
			}
		case *ast.CallExpr:
			if cands[r.object(x.Fun)] != "" {
				worth = true
			}
			if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Apply" && library(r.info.TypeOf(sel.X), "ReplaceSeq") {
				worth = true
			}
		case *ast.BinaryExpr:
			if x.Op == token.ADD {
				if b, ok := r.info.TypeOf(x).(*types.Basic); ok && b.Kind() == types.String {
					worth = true
				}
			}
		}
		return !worth
	})
	return worth
}

func (r *refiner) onlyBuilderJoins(block *ast.BlockStmt, bObj types.Object) bool {
	ok := true
	joins := 0
	walk(block, func(n ast.Node, parents []ast.Node) {
		id, is := n.(*ast.Ident)
		if !is || r.info.Uses[id] != bObj {
			return
		}
		if len(parents) < 3 {
			ok = false
			return
		}
		sel, isSel := parents[len(parents)-1].(*ast.SelectorExpr)
		c, isCall := parents[len(parents)-2].(*ast.CallExpr)
		_, isES := parents[len(parents)-3].(*ast.ExprStmt)
		if !isSel || !isCall || !isES || sel.X != id || c.Fun != sel || len(c.Args) != 2 {
			ok = false
			return
		}
		if sel.Sel.Name != "Join" && sel.Sel.Name != "JoinInt" {
			ok = false
			return
		}
		joins++
	})
	return ok && joins > 0
}

// rewriteBuilderBlock clones a fused loop block, replacing every `bVar.Join(sep, val)` (and
// any immediately preceding `var t string; { ...; t = expr }` or `t := expr` single-use temp)
// with direct writes into `dst`, plus a `dst.Grow(len(xs.Items)*16)` hint before slice ranges.
func (r *refiner) rewriteBuilderBlock(block *ast.BlockStmt, bObj types.Object, dst ast.Expr, firstVar, sepVar, sepConst string, hasConstSep bool, cands map[types.Object]string) *ast.BlockStmt {
	return &ast.BlockStmt{List: r.rewriteBuilderStmts(block.List, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands)}
}

func (r *refiner) rewriteBuilderStmts(stmts []ast.Stmt, bObj types.Object, dst ast.Expr, firstVar, sepVar, sepConst string, hasConstSep bool, cands map[types.Object]string) []ast.Stmt {
	out := make([]ast.Stmt, 0, len(stmts))
	for i := 0; i < len(stmts); i++ {
		// Pattern A: `var t string; { <stmts...>; t = expr }; bVar.Join(sep, t)`
		if i+2 < len(stmts) {
			if tName, innerBlock, expr := heldText(stmts[i], stmts[i+1]); tName != "" {
				if sepArg, valArg, isInt, ok := r.matchBuilderJoin(stmts[i+2], bObj); ok && !isInt {
					if id, isId := ast.Unparen(valArg).(*ast.Ident); isId && id.Name == tName {
						// Rewrite innerBlock, replacing its final `t = expr` with sep + emitInto(dst, expr).
						prefix := make([]ast.Stmt, 0, len(innerBlock.List)-1)
						for _, ps := range innerBlock.List[:len(innerBlock.List)-1] {
							prefix = append(prefix, r.cloneSimpleStmt(ps))
						}
						prefix = append(prefix, r.emitSep(dst, firstVar, sepArg, sepVar, sepConst, hasConstSep)...)
						prefix = append(prefix, r.emitInto(dst, expr, cands)...)
						out = append(out, &ast.BlockStmt{List: prefix})
						i += 2
						continue
					}
				}
			}
		}
		// Pattern B: `t := expr; bVar.Join(sep, t)` (single-use temp produced by fused `map`).
		if i+1 < len(stmts) {
			if a, ok := stmts[i].(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
				if tId, isId := a.Lhs[0].(*ast.Ident); isId {
					if sepArg, valArg, isInt, ok := r.matchBuilderJoin(stmts[i+1], bObj); ok && !isInt {
						if vId, isV := ast.Unparen(valArg).(*ast.Ident); isV && vId.Name == tId.Name {
							// Ensure tId is not read after i+1.
							tObj := r.info.Defs[tId]
							usedLater := false
							for _, later := range stmts[i+2:] {
								if r.uses(later, tObj) {
									usedLater = true
									break
								}
							}
							if !usedLater {
								out = append(out, r.emitSep(dst, firstVar, sepArg, sepVar, sepConst, hasConstSep)...)
								out = append(out, r.emitInto(dst, a.Rhs[0], cands)...)
								i++
								continue
							}
						}
					}
				}
			}
		}
		// Pattern C: direct `bVar.Join(sep, expr)` or `bVar.JoinInt(sep, n)`.
		if sepArg, valArg, isInt, ok := r.matchBuilderJoin(stmts[i], bObj); ok {
			out = append(out, r.emitSep(dst, firstVar, sepArg, sepVar, sepConst, hasConstSep)...)
			if isInt {
				out = append(out, &ast.ExprStmt{X: &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: cloneExprPlain(dst), Sel: ident("WriteInt")},
					Args: []ast.Expr{cloneExprPlain(valArg)},
				}})
			} else {
				out = append(out, r.emitInto(dst, valArg, cands)...)
			}
			continue
		}

		// Recurse into loops/labels/branches, adding pre-size Grow before slice ranges.
		switch s := stmts[i].(type) {
		case *ast.LabeledStmt:
			if rs, isRange := s.Stmt.(*ast.RangeStmt); isRange {
				if sel, ok := ast.Unparen(rs.X).(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" && r.uses(rs.Body, bObj) {
					growArg := &ast.BinaryExpr{
						X:  &ast.CallExpr{Fun: ident("len"), Args: []ast.Expr{cloneExprPlain(rs.X)}},
						Op: token.MUL,
						Y:  &ast.BasicLit{Kind: token.INT, Value: "16"},
					}
					out = append(out, &ast.ExprStmt{X: &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: cloneExprPlain(dst), Sel: ident("Grow")},
						Args: []ast.Expr{growArg},
					}})
				}
				out = append(out, &ast.LabeledStmt{
					Label: ident(s.Label.Name),
					Stmt: &ast.RangeStmt{
						Key:   cloneExprPlain(rs.Key),
						Value: cloneExprPlain(rs.Value),
						Tok:   rs.Tok,
						X:     cloneExprPlain(rs.X),
						Body:  r.rewriteBuilderBlock(rs.Body, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands),
					},
				})
				continue
			}
			inner := r.rewriteBuilderStmts([]ast.Stmt{s.Stmt}, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands)
			if len(inner) == 1 {
				out = append(out, &ast.LabeledStmt{Label: ident(s.Label.Name), Stmt: inner[0]})
			} else {
				out = append(out, &ast.LabeledStmt{Label: ident(s.Label.Name), Stmt: &ast.BlockStmt{List: inner}})
			}
		case *ast.RangeStmt:
			if sel, ok := ast.Unparen(s.X).(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" && r.uses(s.Body, bObj) {
				// Pre-size dst to at least len(xs.Items)*16 bytes (0 alloc when slice is empty).
				growArg := &ast.BinaryExpr{
					X:  &ast.CallExpr{Fun: ident("len"), Args: []ast.Expr{cloneExprPlain(s.X)}},
					Op: token.MUL,
					Y:  &ast.BasicLit{Kind: token.INT, Value: "16"},
				}
				out = append(out, &ast.ExprStmt{X: &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: cloneExprPlain(dst), Sel: ident("Grow")},
					Args: []ast.Expr{growArg},
				}})
			}
			out = append(out, &ast.RangeStmt{
				Key:   cloneExprPlain(s.Key),
				Value: cloneExprPlain(s.Value),
				Tok:   s.Tok,
				X:     cloneExprPlain(s.X),
				Body:  r.rewriteBuilderBlock(s.Body, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands),
			})
		case *ast.ForStmt:
			out = append(out, &ast.ForStmt{
				Init: r.cloneSimpleStmt(s.Init),
				Cond: cloneExprPlain(s.Cond),
				Post: r.cloneSimpleStmt(s.Post),
				Body: r.rewriteBuilderBlock(s.Body, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands),
			})
		case *ast.BlockStmt:
			out = append(out, r.rewriteBuilderBlock(s, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands))
		case *ast.IfStmt:
			cp := &ast.IfStmt{
				Init: r.cloneSimpleStmt(s.Init),
				Cond: cloneExprPlain(s.Cond),
				Body: r.rewriteBuilderBlock(s.Body, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands),
			}
			if s.Else != nil {
				switch e := s.Else.(type) {
				case *ast.BlockStmt:
					cp.Else = r.rewriteBuilderBlock(e, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands)
				case *ast.IfStmt:
					cp.Else = r.rewriteBuilderStmts([]ast.Stmt{e}, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands)[0]
				}
			}
			out = append(out, cp)
		case *ast.SwitchStmt:
			cases := make([]ast.Stmt, len(s.Body.List))
			for j, c := range s.Body.List {
				cc := c.(*ast.CaseClause)
				var list []ast.Expr
				for _, t := range cc.List {
					list = append(list, cloneExprPlain(t))
				}
				cases[j] = &ast.CaseClause{
					List: list,
					Body: r.rewriteBuilderStmts(cc.Body, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands),
				}
			}
			out = append(out, &ast.SwitchStmt{
				Init: r.cloneSimpleStmt(s.Init),
				Tag:  cloneExprPlain(s.Tag),
				Body: &ast.BlockStmt{List: cases},
			})
		case *ast.TypeSwitchStmt:
			cases := make([]ast.Stmt, len(s.Body.List))
			for j, c := range s.Body.List {
				cc := c.(*ast.CaseClause)
				var list []ast.Expr
				for _, t := range cc.List {
					list = append(list, cloneExprPlain(t))
				}
				cases[j] = &ast.CaseClause{
					List: list,
					Body: r.rewriteBuilderStmts(cc.Body, bObj, dst, firstVar, sepVar, sepConst, hasConstSep, cands),
				}
			}
			out = append(out, &ast.TypeSwitchStmt{
				Init:   r.cloneSimpleStmt(s.Init),
				Assign: r.cloneSimpleStmt(s.Assign),
				Body:   &ast.BlockStmt{List: cases},
			})
		default:
			out = append(out, r.cloneSimpleStmt(s))
		}
	}
	return out
}

func (r *refiner) matchBuilderJoin(s ast.Stmt, bObj types.Object) (sepArg, valArg ast.Expr, isInt, ok bool) {
	es, ok := s.(*ast.ExprStmt)
	if !ok {
		return nil, nil, false, false
	}
	c, ok := ast.Unparen(es.X).(*ast.CallExpr)
	if !ok || len(c.Args) != 2 {
		return nil, nil, false, false
	}
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || r.object(sel.X) != bObj {
		return nil, nil, false, false
	}
	if sel.Sel.Name == "Join" {
		return c.Args[0], c.Args[1], false, true
	}
	if sel.Sel.Name == "JoinInt" {
		return c.Args[0], c.Args[1], true, true
	}
	return nil, nil, false, false
}

// emitSep writes the separator before all elements after the first. When the separator is
// known to be `""`, emits nothing at all.
func (r *refiner) emitSep(dst ast.Expr, firstVar string, sepArg ast.Expr, sepVar, sepConst string, hasConstSep bool) []ast.Stmt {
	if firstVar == "" {
		return nil
	}
	var writeStmt ast.Stmt
	if hasConstSep && sepVar != "" {
		if id, ok := ast.Unparen(sepArg).(*ast.Ident); ok && id.Name == sepVar {
			if sepConst == "" {
				return nil
			}
			if len(sepConst) == 1 {
				writeStmt = writeByteStmt(dst, sepConst[0])
			} else {
				writeStmt = writeStringStmt(dst, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(sepConst)})
			}
		}
	}
	if writeStmt == nil {
		if s, ok := r.stringConst(sepArg); ok {
			if s == "" {
				return nil
			}
			if len(s) == 1 {
				writeStmt = writeByteStmt(dst, s[0])
			} else {
				writeStmt = writeStringStmt(dst, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(s)})
			}
		} else {
			writeStmt = writeStringStmt(dst, cloneExprPlain(sepArg))
		}
	}
	return []ast.Stmt{
		&ast.IfStmt{
			Cond: ident(firstVar),
			Body: &ast.BlockStmt{List: []ast.Stmt{
				&ast.AssignStmt{Lhs: []ast.Expr{ident(firstVar)}, Tok: token.ASSIGN, Rhs: []ast.Expr{ident("false")}},
			}},
			Else: &ast.BlockStmt{List: []ast.Stmt{writeStmt}},
		},
	}
}

// emitInto lowers any string-typed expression into direct zero-intermediate writes into `dst` (`*rt.Builder`).
func (r *refiner) emitInto(dst ast.Expr, e ast.Expr, cands map[types.Object]string) []ast.Stmt {
	e = ast.Unparen(e)
	// 1. String concatenation `a + b`: recursively emit parts in exact left-to-right order.
	if bin, ok := e.(*ast.BinaryExpr); ok && bin.Op == token.ADD {
		out := r.emitInto(dst, bin.X, cands)
		out = append(out, r.emitInto(dst, bin.Y, cands)...)
		return out
	}
	// 2. String literal: skip "", use WriteByte for 1-byte strings, WriteString otherwise.
	if s, ok := r.stringConst(e); ok {
		if s == "" {
			return nil
		}
		if len(s) == 1 {
			return []ast.Stmt{writeByteStmt(dst, s[0])}
		}
		return []ast.Stmt{writeStringStmt(dst, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(s)})}
	}
	// 3. Call expressions: recursive/helper `__into`, ReplaceSeq.WriteTo, Int.Show, FloatText/BoolText/Text.
	if c, ok := e.(*ast.CallExpr); ok {
		// Candidate function `G(args...)` -> `G__into(dst, args...)`
		if obj := r.object(c.Fun); obj != nil && cands[obj] != "" {
			args := make([]ast.Expr, 0, len(c.Args)+1)
			args = append(args, cloneExprPlain(dst))
			for _, a := range c.Args {
				args = append(args, cloneExprPlain(a))
			}
			return []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{Fun: ident(cands[obj]), Args: args}}}
		}
		if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok {
			// `repl__N.Apply(arg)` -> `repl__N.WriteTo(dst, arg)`
			if sel.Sel.Name == "Apply" && len(c.Args) == 1 && library(r.info.TypeOf(sel.X), "ReplaceSeq") {
				return []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: cloneExprPlain(sel.X), Sel: ident("WriteTo")},
					Args: []ast.Expr{cloneExprPlain(dst), cloneExprPlain(c.Args[0])},
				}}}
			}
			// `n.Show()` on rt.Int -> `dst.WriteInt(n)`
			if sel.Sel.Name == "Show" && len(c.Args) == 0 && library(r.info.TypeOf(sel.X), "Int") {
				return []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: cloneExprPlain(dst), Sel: ident("WriteInt")},
					Args: []ast.Expr{cloneExprPlain(sel.X)},
				}}}
			}
			// `rt.FloatText(x)` / `rt.BoolText(x)` / `rt.Text(x)`
			if pkg, ok := r.object(sel.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" && len(c.Args) == 1 {
				switch sel.Sel.Name {
				case "FloatText":
					return []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: cloneExprPlain(dst), Sel: ident("WriteFloat")},
						Args: []ast.Expr{cloneExprPlain(c.Args[0])},
					}}}
				case "BoolText":
					return []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: cloneExprPlain(dst), Sel: ident("WriteBool")},
						Args: []ast.Expr{cloneExprPlain(c.Args[0])},
					}}}
				case "Text":
					if b, ok := r.info.TypeOf(c.Args[0]).(*types.Basic); ok {
						if b.Kind() == types.Float64 {
							return []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
								Fun:  &ast.SelectorExpr{X: cloneExprPlain(dst), Sel: ident("WriteFloat")},
								Args: []ast.Expr{cloneExprPlain(c.Args[0])},
							}}}
						}
						if b.Kind() == types.Bool {
							return []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
								Fun:  &ast.SelectorExpr{X: cloneExprPlain(dst), Sel: ident("WriteBool")},
								Args: []ast.Expr{cloneExprPlain(c.Args[0])},
							}}}
						}
					}
				}
			}
		}
	}
	return []ast.Stmt{writeStringStmt(dst, cloneExprPlain(e))}
}

func writeByteStmt(dst ast.Expr, b byte) ast.Stmt {
	return &ast.ExprStmt{X: &ast.CallExpr{
		Fun:  &ast.SelectorExpr{X: cloneExprPlain(dst), Sel: ident("AddByte")},
		Args: []ast.Expr{&ast.BasicLit{Kind: token.CHAR, Value: strconv.QuoteRune(rune(b))}},
	}}
}

func writeStringStmt(dst ast.Expr, s ast.Expr) ast.Stmt {
	return &ast.ExprStmt{X: &ast.CallExpr{
		Fun:  &ast.SelectorExpr{X: cloneExprPlain(dst), Sel: ident("WriteString")},
		Args: []ast.Expr{s},
	}}
}

func flattenAddParts(e ast.Expr) []ast.Expr {
	e = ast.Unparen(e)
	if bin, ok := e.(*ast.BinaryExpr); ok && bin.Op == token.ADD {
		return append(flattenAddParts(bin.X), flattenAddParts(bin.Y)...)
	}
	return []ast.Expr{e}
}

// cloneSimpleStmt deep-copies a non-return statement (used when cloning functions into `__into`).
func (r *refiner) cloneSimpleStmt(s ast.Stmt) ast.Stmt {
	if s == nil {
		return nil
	}
	switch x := s.(type) {
	case *ast.AssignStmt:
		lhs := make([]ast.Expr, len(x.Lhs))
		for i, e := range x.Lhs {
			lhs[i] = cloneExprPlain(e)
		}
		rhs := make([]ast.Expr, len(x.Rhs))
		for i, e := range x.Rhs {
			rhs[i] = cloneExprPlain(e)
		}
		return &ast.AssignStmt{Lhs: lhs, Tok: x.Tok, Rhs: rhs}
	case *ast.ExprStmt:
		return &ast.ExprStmt{X: cloneExprPlain(x.X)}
	case *ast.IncDecStmt:
		return &ast.IncDecStmt{X: cloneExprPlain(x.X), Tok: x.Tok}
	case *ast.BranchStmt:
		cp := &ast.BranchStmt{Tok: x.Tok}
		if x.Label != nil {
			cp.Label = ident(x.Label.Name)
		}
		return cp
	case *ast.DeclStmt:
		gen, ok := x.Decl.(*ast.GenDecl)
		if !ok {
			return x
		}
		specs := make([]ast.Spec, len(gen.Specs))
		for i, sp := range gen.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok {
				specs[i] = sp
				continue
			}
			names := make([]*ast.Ident, len(vs.Names))
			for j, n := range vs.Names {
				names[j] = ident(n.Name)
			}
			// Leave Values nil when empty: go/printer tests `Values != nil` (not len > 0)
			// to decide whether to emit `=` after a ValueSpec.
			var vals []ast.Expr
			if len(vs.Values) > 0 {
				vals = make([]ast.Expr, len(vs.Values))
				for j, v := range vs.Values {
					vals[j] = cloneExprPlain(v)
				}
			}
			specs[i] = &ast.ValueSpec{Names: names, Type: cloneExprPlain(vs.Type), Values: vals}
		}
		return &ast.DeclStmt{Decl: &ast.GenDecl{Tok: gen.Tok, Specs: specs}}
	case *ast.BlockStmt:
		list := make([]ast.Stmt, len(x.List))
		for i, st := range x.List {
			list[i] = r.cloneSimpleStmt(st)
		}
		return &ast.BlockStmt{List: list}
	case *ast.LabeledStmt:
		return &ast.LabeledStmt{Label: ident(x.Label.Name), Stmt: r.cloneSimpleStmt(x.Stmt)}
	case *ast.IfStmt:
		cp := &ast.IfStmt{
			Init: r.cloneSimpleStmt(x.Init),
			Cond: cloneExprPlain(x.Cond),
			Body: r.cloneSimpleStmt(x.Body).(*ast.BlockStmt),
		}
		if x.Else != nil {
			cp.Else = r.cloneSimpleStmt(x.Else)
		}
		return cp
	case *ast.ForStmt:
		return &ast.ForStmt{
			Init: r.cloneSimpleStmt(x.Init),
			Cond: cloneExprPlain(x.Cond),
			Post: r.cloneSimpleStmt(x.Post),
			Body: r.cloneSimpleStmt(x.Body).(*ast.BlockStmt),
		}
	case *ast.RangeStmt:
		return &ast.RangeStmt{
			Key:   cloneExprPlain(x.Key),
			Value: cloneExprPlain(x.Value),
			Tok:   x.Tok,
			X:     cloneExprPlain(x.X),
			Body:  r.cloneSimpleStmt(x.Body).(*ast.BlockStmt),
		}
	case *ast.ReturnStmt:
		res := make([]ast.Expr, len(x.Results))
		for i, e := range x.Results {
			res[i] = cloneExprPlain(e)
		}
		return &ast.ReturnStmt{Results: res}
	case *ast.EmptyStmt:
		return &ast.EmptyStmt{}
	}
	return s
}

// cloneExprPlain deep-copies an expression or type AST without position info so the
// original and generated `__into` functions never share mutable AST nodes.
func cloneExprPlain(e ast.Expr) ast.Expr {
	if e == nil {
		return nil
	}
	switch x := e.(type) {
	case *ast.Ident:
		return ident(x.Name)
	case *ast.BasicLit:
		return &ast.BasicLit{Kind: x.Kind, Value: x.Value}
	case *ast.ParenExpr:
		return &ast.ParenExpr{X: cloneExprPlain(x.X)}
	case *ast.UnaryExpr:
		return &ast.UnaryExpr{Op: x.Op, X: cloneExprPlain(x.X)}
	case *ast.BinaryExpr:
		return &ast.BinaryExpr{X: cloneExprPlain(x.X), Op: x.Op, Y: cloneExprPlain(x.Y)}
	case *ast.SelectorExpr:
		return &ast.SelectorExpr{X: cloneExprPlain(x.X), Sel: ident(x.Sel.Name)}
	case *ast.StarExpr:
		return &ast.StarExpr{X: cloneExprPlain(x.X)}
	case *ast.ArrayType:
		return &ast.ArrayType{Len: cloneExprPlain(x.Len), Elt: cloneExprPlain(x.Elt)}
	case *ast.IndexExpr:
		return &ast.IndexExpr{X: cloneExprPlain(x.X), Index: cloneExprPlain(x.Index)}
	case *ast.IndexListExpr:
		idx := make([]ast.Expr, len(x.Indices))
		for i, ind := range x.Indices {
			idx[i] = cloneExprPlain(ind)
		}
		return &ast.IndexListExpr{X: cloneExprPlain(x.X), Indices: idx}
	case *ast.SliceExpr:
		return &ast.SliceExpr{
			X: cloneExprPlain(x.X), Low: cloneExprPlain(x.Low), High: cloneExprPlain(x.High), Max: cloneExprPlain(x.Max), Slice3: x.Slice3,
		}
	case *ast.CallExpr:
		args := make([]ast.Expr, len(x.Args))
		for i, a := range x.Args {
			args[i] = cloneExprPlain(a)
		}
		return &ast.CallExpr{Fun: cloneExprPlain(x.Fun), Args: args, Ellipsis: x.Ellipsis}
	case *ast.TypeAssertExpr:
		return &ast.TypeAssertExpr{X: cloneExprPlain(x.X), Type: cloneExprPlain(x.Type)}
	case *ast.CompositeLit:
		elts := make([]ast.Expr, len(x.Elts))
		for i, el := range x.Elts {
			elts[i] = cloneExprPlain(el)
		}
		return &ast.CompositeLit{Type: cloneExprPlain(x.Type), Elts: elts}
	case *ast.KeyValueExpr:
		return &ast.KeyValueExpr{Key: cloneExprPlain(x.Key), Value: cloneExprPlain(x.Value)}
	case *ast.FuncType:
		return cloneFuncTypePlain(x)
	case *ast.FuncLit:
		// Keep FuncLit intact via a deep statement clone so nested callbacks work safely.
		var r refiner
		return &ast.FuncLit{Type: cloneFuncTypePlain(x.Type), Body: r.cloneSimpleStmt(x.Body).(*ast.BlockStmt)}
	case *ast.InterfaceType:
		return x
	case *ast.MapType:
		return &ast.MapType{Key: cloneExprPlain(x.Key), Value: cloneExprPlain(x.Value)}
	case *ast.StructType:
		return x
	}
	return e
}

func cloneFuncTypePlain(ft *ast.FuncType) *ast.FuncType {
	cloneFields := func(fl *ast.FieldList) *ast.FieldList {
		if fl == nil {
			return nil
		}
		out := make([]*ast.Field, len(fl.List))
		for i, f := range fl.List {
			names := make([]*ast.Ident, len(f.Names))
			for j, n := range f.Names {
				names[j] = ident(n.Name)
			}
			out[i] = &ast.Field{Names: names, Type: cloneExprPlain(f.Type)}
		}
		return &ast.FieldList{List: out}
	}
	return &ast.FuncType{Params: cloneFields(ft.Params), Results: cloneFields(ft.Results)}
}
