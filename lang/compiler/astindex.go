// Whole-Program AST Knowledge Graph (`astIndex`).
//
// Built once per parsed/bundled TypeScript program in a single O(N) pass over `p.tree.root`,
// `astIndex` centralizes structural facts about declarations, type aliases, record function
// fields, top-level constant dependency order, call/recursion graph (Tarjan SCC), and
// codegen/optimization eligibility so rules, Stage-1 codegen, and generated-Go metadata
// share one coherent whole-AST view instead of re-scanning the AST ad hoc.
package main

import (
	"fmt"
	"slices"
	"strings"
)

// aliasDef describes a top-level `type Name<Params...> = Body`.
type aliasDef struct {
	name   string
	params []string
	body   string
	node   *node
}

// astIndex is the whole-program structural index computed once per program.
type astIndex struct {
	consts        map[string]*node           // top-level `const` kVarDecl by name
	funcs         map[string]*node           // top-level arrow functions by name
	aliases       map[string]aliasDef        // top-level type aliases (including generic params)
	funcFields    map[string]map[string]bool // type name -> function-typed field names (replaces O(N^2) computed())
	anonFuncField map[string]bool            // function-typed field names inside inline/anonymous record literals
	callGraph     map[string][]string        // top-level fn -> direct top-level callees
	recursive     map[string]bool            // top-level fns participating in direct or mutual recursion (Tarjan SCC)
	capturedFuncs map[string]bool            // top-level fns referenced outside call position (escaping values)
	totalDecls    int
	totalAliases  int
}

// ensureIndex builds and caches the whole-program AST index on p.
func (p *program) ensureIndex() *astIndex {
	if p.index != nil {
		return p.index
	}
	p.index = buildASTIndex(p)
	return p.index
}

// buildASTIndex walks p.tree.root once to populate declarations, aliases, record function
// fields, top-level call graph, Tarjan SCC recursion sets, and escaping function values.
func buildASTIndex(p *program) *astIndex {
	idx := &astIndex{
		consts:        map[string]*node{},
		funcs:         map[string]*node{},
		aliases:       map[string]aliasDef{},
		funcFields:    map[string]map[string]bool{},
		anonFuncField: map[string]bool{},
		callGraph:     map[string][]string{},
		recursive:     map[string]bool{},
		capturedFuncs: map[string]bool{},
	}
	if p.tree.root == nil {
		return idx
	}

	// Pass 1: collect all top-level type aliases and const/function declarations.
	for _, s := range p.tree.root.kids {
		switch s.kind {
		case kTypeAlias:
			idx.totalAliases++
			nameNode := s.child(kIdentifier)
			if nameNode == nil {
				continue
			}
			var tparams []string
			for _, k := range s.kids {
				if k.kind == kTypeParam {
					tparams = append(tparams, k.kids[0].text)
				}
			}
			rhs := s.kids[len(s.kids)-1]
			idx.aliases[nameNode.text] = aliasDef{
				name:   nameNode.text,
				params: tparams,
				body:   strings.TrimSpace(p.sourceOf(rhs)),
				node:   rhs,
			}
		case kVarStmt:
			list := s.child(kVarDeclList)
			if list == nil || len(list.kids) == 0 {
				continue
			}
			d := list.child(kVarDecl)
			if d == nil || len(d.kids) < 2 || d.kids[0].kind != kIdentifier {
				continue
			}
			idx.totalDecls++
			name := d.kids[0].text
			idx.consts[name] = d
			if rhs := d.kids[len(d.kids)-1]; rhs.kind == kArrowFn {
				idx.funcs[name] = rhs
			}
		}
	}

	// Pass 2: index function-typed fields per named type (and anonymous inline object types)
	// so `Total<R>` checks only fields belonging to the actual receiver type (C10).
	isFuncTypeNode := func(n *node) bool {
		if n == nil {
			return false
		}
		if n.kind == kFunctionType {
			return true
		}
		if n.kind == kTypeRef {
			expanded := idx.expandAlias(strings.TrimSpace(p.sourceOf(n)))
			return strings.Contains(expanded, "=>")
		}
		return false
	}
	var collectFields func(owner string, n *node)
	collectFields = func(owner string, n *node) {
		if n == nil {
			return
		}
		if n.kind == kPropertySig && len(n.kids) >= 2 {
			if fname := n.child(kIdentifier); fname != nil && isFuncTypeNode(n.kids[len(n.kids)-1]) {
				if owner != "" {
					if idx.funcFields[owner] == nil {
						idx.funcFields[owner] = map[string]bool{}
					}
					idx.funcFields[owner][fname.text] = true
				} else {
					idx.anonFuncField[fname.text] = true
				}
			}
		}
		for _, k := range n.kids {
			collectFields(owner, k)
		}
	}
	for name, a := range idx.aliases {
		collectFields(name, a.node)
	}
	for _, s := range p.tree.root.kids {
		if s.kind == kVarStmt {
			collectFields("", s)
		}
	}

	// Pass 3: build top-level call graph and mark captured (first-class value) top-level functions.
	var scanRefs func(caller string, n *node, bound map[string]bool)
	scanRefs = func(caller string, n *node, bound map[string]bool) {
		if n == nil || slices.Contains(typeNodes, n.kind) {
			return
		}
		if n.kind == kArrowFn || n.kind == kFunctionExpr {
			inner := map[string]bool{}
			for k := range bound {
				inner[k] = true
			}
			for _, k := range n.kids {
				if k.kind == kParameter {
					for _, id := range identifiers(k.kids[0]) {
						inner[id] = true
					}
				}
			}
			bound = inner
		}
		if n.kind == kBlock {
			inner := map[string]bool{}
			for k := range bound {
				inner[k] = true
			}
			for _, st := range n.kids {
				if st.kind == kVarStmt {
					if d := st.child(kVarDeclList).child(kVarDecl); d != nil {
						scanRefs(caller, d.kids[len(d.kids)-1], inner)
						for _, id := range identifiers(d.kids[0]) {
							inner[id] = true
						}
						continue
					}
				}
				scanRefs(caller, st, inner)
			}
			return
		}
		if n.kind == kIdentifier && isReference(n) && !bound[n.text] && idx.funcs[n.text] != nil {
			isDirectCall := n.parent != nil && n.parent.kind == kCall && n.parent.kids[0] == n
			if caller != "" {
				if !slices.Contains(idx.callGraph[caller], n.text) {
					idx.callGraph[caller] = append(idx.callGraph[caller], n.text)
				}
			}
			if !isDirectCall {
				idx.capturedFuncs[n.text] = true
			}
		}
		for _, k := range n.kids {
			scanRefs(caller, k, bound)
		}
	}
	for name, fn := range idx.funcs {
		scanRefs(name, fn, map[string]bool{})
	}
	for name, d := range idx.consts {
		if idx.funcs[name] == nil {
			scanRefs("", d.kids[len(d.kids)-1], map[string]bool{})
		}
	}

	// Pass 4: Tarjan SCC over top-level callGraph to identify every recursive/mutually-recursive fn.
	var (
		nextID  = 1
		disc    = map[string]int{}
		low     = map[string]int{}
		onStack = map[string]bool{}
		stack   []string
		dfs     func(v string)
	)
	dfs = func(v string) {
		disc[v], low[v] = nextID, nextID
		nextID++
		stack = append(stack, v)
		onStack[v] = true
		for _, w := range idx.callGraph[v] {
			if disc[w] == 0 {
				dfs(w)
				if low[w] < low[v] {
					low[v] = low[w]
				}
			} else if onStack[w] {
				if disc[w] < low[v] {
					low[v] = disc[w]
				}
			}
		}
		if low[v] == disc[v] {
			var scc []string
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				scc = append(scc, w)
				if w == v {
					break
				}
			}
			if len(scc) > 1 {
				for _, m := range scc {
					idx.recursive[m] = true
				}
			} else if len(scc) == 1 && slices.Contains(idx.callGraph[v], v) {
				idx.recursive[v] = true
			}
		}
	}
	for name := range idx.funcs {
		if disc[name] == 0 {
			dfs(name)
		}
	}

	return idx
}

// expandAlias recursively expands top-level type aliases (both plain `Ticket` and generic
// `Box<Int>`, as well as aliases nested inside type arguments like `List<Ticket>`) up to
// a bounded depth (`C10`, `C12`).
func (idx *astIndex) expandAlias(written string) string {
	return idx.expandAliasDepth(strings.TrimSpace(written), 0)
}

func (idx *astIndex) expandAliasDepth(written string, depth int) string {
	if depth >= 10 || written == "" {
		return written
	}
	// Strip outer parentheses if balanced.
	for strings.HasPrefix(written, "(") && strings.HasSuffix(written, ")") && balancedParens(written[1:len(written)-1]) {
		written = strings.TrimSpace(written[1 : len(written)-1])
	}
	// Top-level union/intersection splitting: expand each member.
	if parts := splitTopLevel(written, '|'); len(parts) > 1 {
		for i, part := range parts {
			parts[i] = idx.expandAliasDepth(strings.TrimSpace(part), depth+1)
		}
		return strings.Join(parts, " | ")
	}
	if parts := splitTopLevel(written, '&'); len(parts) > 1 {
		for i, part := range parts {
			parts[i] = idx.expandAliasDepth(strings.TrimSpace(part), depth+1)
		}
		return strings.Join(parts, " & ")
	}
	// Check `Name` or `Name<Arg1, Arg2, ...>`.
	head, rest, hasArgs := strings.Cut(written, "<")
	head = strings.TrimSpace(head)
	if !hasArgs {
		if def, ok := idx.aliases[head]; ok && len(def.params) == 0 {
			return idx.expandAliasDepth(def.body, depth+1)
		}
		return written
	}
	if !strings.HasSuffix(rest, ">") {
		return written
	}
	rawArgs := splitTopLevel(rest[:len(rest)-1], ',')
	expArgs := make([]string, len(rawArgs))
	for i, a := range rawArgs {
		expArgs[i] = idx.expandAliasDepth(strings.TrimSpace(a), depth+1)
	}
	if def, ok := idx.aliases[head]; ok {
		body := def.body
		for i, param := range def.params {
			if i < len(expArgs) {
				body = replaceTypeWord(body, param, expArgs[i])
			}
		}
		return idx.expandAliasDepth(body, depth+1)
	}
	return head + "<" + strings.Join(expArgs, ", ") + ">"
}

// hasFuncField reports whether receiverType (as printed by tsc) declares a function-typed
// field named `field` (C10: replaces the O(N^2) bare-name AST scan in linear.go).
func (idx *astIndex) hasFuncField(receiverType, field string) bool {
	// Built-in prelude types (List, Dict, Option, Result, Vec, Bytes, String, Integer, Grammar,
	// Lexer, Regex, Stream, IO, STM, Ref, Channel, Scope, Fiber, Reader, Writer, Service, etc.)
	// only expose compiler-checked/pure library methods, never unchecked user function fields.
	base, _, _ := strings.Cut(strings.TrimSpace(receiverType), "<")
	base = strings.TrimSpace(base)
	if base != "" && base[0] != '{' {
		if fields, ok := idx.funcFields[base]; ok {
			return fields[field]
		}
		// Check expanded alias target (e.g. `type Foo = Bar` or `type Foo = { f: () => Int }`).
		if def, ok := idx.aliases[base]; ok {
			if fields := idx.funcFields[base]; fields[field] {
				return true
			}
			exp := idx.expandAlias(def.body)
			eb, _, _ := strings.Cut(exp, "<")
			if fields := idx.funcFields[strings.TrimSpace(eb)]; fields[field] {
				return true
			}
		}
		// Typeclass dictionaries (`Eq<T>`, `Ord<T>`, `Show<T>`, `Functor<F>`, `Monad<F>`) have
		// function fields that may hold user-supplied recursive functions (`C10`).
		switch base {
		case "Eq":
			return field == "equals"
		case "Ord":
			return field == "equals" || field == "compare"
		case "Show":
			return field == "show"
		case "Functor":
			return field == "map"
		case "Monad":
			return field == "map" || field == "pure" || field == "andThen"
		}
		return false
	}
	// Inline object literal type `{ readonly f: ... }`: check anonymous function field table
	// AND verify the field actually appears with `=>` in the receiver type string.
	return idx.anonFuncField[field] && strings.Contains(receiverType, field+":") && strings.Contains(receiverType, "=>")
}

// orderTopDecls sorts top-level declarations so every `newtype` runs as early as possible
// (before schemas that read its check), while STRICTLY respecting value dependencies so a
// `newtype` whose predicate references an earlier `const EMAIL_RE = regex(...)` always runs
// AFTER `EMAIL_RE` (`C16.3`). Preserves source order among independent declarations.
func (idx *astIndex) orderTopDecls(values []*node) []*node {
	n := len(values)
	if n <= 1 {
		return values
	}
	posOf := map[string]int{}
	isNewtype := make([]bool, n)
	isConst := make([]bool, n)
	for i, d := range values {
		name := d.kids[0].text
		posOf[name] = i
		v := d.kids[len(d.kids)-1]
		if v.kind != kArrowFn {
			isConst[i] = true
		}
		if v.kind == kCall && v.kids[0].kind == kIdentifier && v.kids[0].text == "newtype" {
			isNewtype[i] = true
		}
	}
	// Build dependency edges dep -> user among non-function top-level consts.
	// If constant i references constant j (directly or through a top-level function),
	// then j MUST be initialized before i.
	adj := make([][]int, n)
	indeg := make([]int, n)
	edgeSeen := map[[2]int]bool{}
	for i, d := range values {
		if !isConst[i] || d.kids[0].text == "main" {
			continue
		}
		visitedFn := map[string]bool{}
		var walkDeps func(x *node)
		walkDeps = func(x *node) {
			if x == nil || slices.Contains(typeNodes, x.kind) {
				return
			}
			if x.kind == kIdentifier && isReference(x) {
				if j, ok := posOf[x.text]; ok && j != i {
					if isConst[j] {
						key := [2]int{j, i}
						if !edgeSeen[key] {
							edgeSeen[key] = true
							adj[j] = append(adj[j], i)
							indeg[i]++
						}
					} else if fn := idx.funcs[x.text]; fn != nil && !visitedFn[x.text] {
						visitedFn[x.text] = true
						walkDeps(fn)
					}
				}
			}
			for _, k := range x.kids {
				walkDeps(k)
			}
		}
		walkDeps(d.kids[len(d.kids)-1])
	}
	// Priority Kahn's topological sort: among ready nodes (indeg == 0), prefer `newtype`
	// declarations (so schemas can always reference their validators), breaking ties by
	// original source position.
	ready := make([]int, 0, n)
	for i := range n {
		if indeg[i] == 0 {
			ready = append(ready, i)
		}
	}
	priority := func(a, b int) int {
		if isNewtype[a] != isNewtype[b] {
			if isNewtype[a] {
				return -1
			}
			return 1
		}
		return a - b
	}
	out := make([]*node, 0, n)
	emitted := make([]bool, n)
	for len(ready) > 0 {
		slices.SortFunc(ready, priority)
		cur := ready[0]
		ready = ready[1:]
		emitted[cur] = true
		out = append(out, values[cur])
		for _, nxt := range adj[cur] {
			indeg[nxt]--
			if indeg[nxt] == 0 {
				ready = append(ready, nxt)
			}
		}
	}
	// If any cycle existed (already caught by initialised()), append remaining in source order.
	for i := range n {
		if !emitted[i] {
			out = append(out, values[i])
		}
	}
	return out
}

// summaryComment returns a concise single-line AST metadata header for generated Go.
func (idx *astIndex) summaryComment() string {
	return fmt.Sprintf("// [ast] decls=%d funcs=%d (recursive=%d, captured=%d) aliases=%d",
		idx.totalDecls, len(idx.funcs), len(idx.recursive), len(idx.capturedFuncs), idx.totalAliases)
}

// specializeNilLeafUnions identifies non-generic 2-variant recursive sum types where one
// variant has 0 fields (empty/leaf) and the other has >=1 fields (node), and marks them
// for nil-leaf pointer specialization (`type U = *U__node`, `OPT-C8`). Any union whose
// name appears inside another union type (`U | Other`, widened to `any`) is skipped so
// runtime type switches on `any` unions remain 100% unambiguous.
func (e *emitter) specializeNilLeafUnions() {
	inOuterUnion := map[string]bool{}
	var scanUnions func(n *node)
	scanUnions = func(n *node) {
		if n == nil {
			return
		}
		if n.kind == kUnionType {
			for _, m := range n.kids {
				if m.kind == kTypeRef && len(m.kids) > 0 && m.kids[0].kind == kIdentifier {
					inOuterUnion[m.kids[0].text] = true
				}
			}
		}
		for _, k := range n.kids {
			scanUnions(k)
		}
	}
	scanUnions(e.tree.root)

	for tsName, u := range e.reg.unions {
		if u.builtin || len(u.params) > 0 || len(u.loose) > 0 || u.by != "" || u.told != "" {
			continue
		}
		if len(u.variants) != 2 || inOuterUnion[tsName] {
			continue
		}
		if !e.holdsItself(named(tUnion, u.name)) {
			continue
		}
		v0, v1 := u.variants[0], u.variants[1]
		switch {
		case len(v0.fields) == 0 && len(v1.fields) > 0:
			u.nilLeaf = true
			u.emptyVar, u.payloadVar = v0, v1
			u.emptyRank, u.payloadRank = 0, 1
		case len(v1.fields) == 0 && len(v0.fields) > 0:
			u.nilLeaf = true
			u.emptyVar, u.payloadVar = v1, v0
			u.emptyRank, u.payloadRank = 1, 0
		}
	}
}

func balancedParens(s string) bool {
	d := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			d++
		case ')':
			d--
			if d < 0 {
				return false
			}
		}
	}
	return d == 0
}

func splitTopLevel(s string, sep byte) []string {
	var parts []string
	angle, paren, brace, brack := 0, 0, 0, 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '<':
			angle++
		case '>':
			if i > 0 && s[i-1] == '=' { // `=>` arrow
				continue
			}
			if angle > 0 {
				angle--
			}
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			}
		case '{':
			brace++
		case '}':
			if brace > 0 {
				brace--
			}
		case '[':
			brack++
		case ']':
			if brack > 0 {
				brack--
			}
		default:
			if s[i] == sep && angle == 0 && paren == 0 && brace == 0 && brack == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
}

func replaceTypeWord(body, param, replacement string) string {
	isWord := func(b byte) bool {
		return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' || b == '$'
	}
	var out strings.Builder
	for i := 0; i < len(body); {
		if strings.HasPrefix(body[i:], param) {
			prevOk := i == 0 || !isWord(body[i-1])
			nextOk := i+len(param) == len(body) || !isWord(body[i+len(param)])
			if prevOk && nextOk {
				out.WriteString(replacement)
				i += len(param)
				continue
			}
		}
		out.WriteByte(body[i])
		i++
	}
	return out.String()
}
