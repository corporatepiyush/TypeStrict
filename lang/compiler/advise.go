// `advise` walks the whole program, across files and through calls, for work that grows with
// the square of the input and for other shapes the compiler will not rewrite by itself,
// because doing so would change what the program says.
package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

var perItem = map[string]bool{"map": true, "filter": true, "fold": true, "forEach": true, "count": true, "flatMap": true,
	"any": true, "all": true, "parallel": true, "find": true, "takeWhile": true, "partition": true, "keep": true}

var linear = map[string]bool{"find": true, "any": true, "all": true, "count": true, "filter": true, "fold": true,
	"map": true, "sortBy": true, "unique": true, "groupBy": true, "reverse": true, "sum": true}

// scan is a pass over a whole list: which list, and through which functions it is reached.
type scan struct {
	list string // a parameter or top-level name
	via  []string
}

// adviser finds repeated linear scans, the usual way a correct program turns quadratic, and suggests a better one.
type adviser struct {
	p     *program
	names names
	seen  map[string][]scan // what each function scans
	busy  map[string]bool
	found map[string]bool
}

// root is the name an expression like `xs.filter(f).map(g)` reads from.
func root(n *node) string {
	for {
		n = unparen(n)
		switch {
		case n.kind == kPropAccess:
			n = n.kids[0]
		case n.kind == kCall && n.kids[0].kind == kPropAccess:
			n = n.kids[0]
		case n.kind == kIdentifier:
			return n.text
		default:
			return ""
		}
	}
}

// isList tells lists from other values, since only their scans cost a walk.
func (a *adviser) isList(n *node) bool {
	return strings.HasPrefix(a.p.typeString(a.p.typeOf(n).ID), "List<") || strings.HasPrefix(a.p.typeString(a.p.typeOf(n).ID), "NonEmptyList<")
}

// direct lists the passes an expression makes over lists, itself or through what it calls.
func (a *adviser) direct(n *node, visit func(at *node, s scan)) {
	if recv, name, _, ok := isMethod(n); ok && linear[name] && a.isList(recv) {
		if r := root(recv); r != "" {
			visit(n, scan{list: r})
		}
	}
	if n.kind == kCall && n.kids[0].kind == kIdentifier {
		callee, args := n.kids[0].text, callArgs(n)
		if fn := a.names.functions[callee]; fn != nil {
			params := parts(fn).params
			for _, s := range a.scans(callee) {
				list := s.list
				// what the callee calls a parameter, the caller calls an argument
				for i, p := range params {
					if p.kids[0].text == s.list && i < len(args) {
						list = root(args[i])
					}
				}
				if list != "" {
					visit(n, scan{list, append([]string{callee}, s.via...)})
				}
			}
		}
	}
}

// isMethod splits `recv.name(args)`, the shape every list operation has.
func isMethod(n *node) (recv *node, name string, args []*node, ok bool) {
	if n.kind != kCall || n.kids[0].kind != kPropAccess {
		return nil, "", nil, false
	}
	return n.kids[0].kids[0], n.kids[0].kids[1].text, callArgs(n), true
}

// scans lists what a function walks in full, so a call to it inside a loop counts as a scan too.
func (a *adviser) scans(function string) []scan {
	if s, ok := a.seen[function]; ok {
		return s
	}
	if a.busy[function] {
		return nil
	}
	a.busy[function] = true
	var out []scan
	var walk func(n *node)
	walk = func(n *node) {
		if slices.Contains(typeNodes, n.kind) {
			return
		}
		a.direct(n, func(_ *node, s scan) {
			if len(out) < 8 && !slices.ContainsFunc(out, func(o scan) bool { return o.list == s.list }) {
				out = append(out, s)
			}
		})
		for _, k := range n.kids {
			walk(k)
		}
	}
	walk(parts(a.names.functions[function]).body)
	a.seen[function] = out
	return out
}

// say records one hint at a source position, once.
func (a *adviser) say(at *node, format string, args ...any) {
	a.found[a.p.where(at.pos)+" "+fmt.Sprintf(format, args...)] = true
}

// walk looks for passes made once per item of another pass. bound holds the names that
// change from item to item: a list that depends on them is a different list each time.
func (a *adviser) walk(n *node, function string, bound map[string]bool) {
	if slices.Contains(typeNodes, n.kind) {
		return
	}
	if len(bound) > 0 {
		a.direct(n, func(at *node, s scan) {
			if bound[s.list] {
				return
			}
			through := ""
			if len(s.via) > 0 {
				through = " (through `" + strings.Join(s.via, "`, `") + "`)"
			}
			a.say(at, "`%s` is read from end to end once for every item here%s: build a `dict` from it once, or use `joinOn`", s.list, through)
		})
	}
	if recv, name, args, ok := isMethod(n); ok {
		if name == "len" {
			if _, inner, _, ok := isMethod(unparen(recv)); ok && inner == "filter" {
				a.say(n, "`.filter(f).len()` builds a list only to count it: `.count(f)`")
			}
		}
		if (name == "take" || name == "reverse") && a.isList(recv) {
			if _, inner, _, ok := isMethod(unparen(recv)); ok && inner == "sortBy" {
				a.say(n, "sorting to take from one end reads everything many times over: `max` / `min` find one value in a single pass")
			}
		}
		if perItem[name] && a.isList(recv) {
			a.walk(recv, function, bound)
			for _, arg := range args {
				if arg.kind != kArrowFn {
					a.walk(arg, function, bound)
					continue
				}
				inner := map[string]bool{"": true}
				for k := range bound {
					inner[k] = true
				}
				for _, p := range parts(arg).params {
					for _, id := range identifiers(p.kids[0]) {
						inner[id] = true
					}
				}
				a.walk(parts(arg).body, function, inner)
			}
			return
		}
	}
	// what is computed from a changing name changes too
	if n.kind == kVarDecl && len(bound) > 0 && slices.ContainsFunc(identifiers(n.kids[len(n.kids)-1]), func(id string) bool { return bound[id] }) {
		for _, id := range identifiers(n.kids[0]) {
			bound[id] = true
		}
	}
	for _, k := range n.kids {
		a.walk(k, function, bound)
	}
}

// advise returns the performance hints shown to the programmer by `langc advise`.
func advise(p *program) []string {
	a := &adviser{p, programNames(p.tree.root), map[string][]scan{}, map[string]bool{}, map[string]bool{}}
	var functions []string
	for name := range a.names.functions {
		functions = append(functions, name)
	}
	sort.Strings(functions)
	for _, name := range functions {
		a.walk(parts(a.names.functions[name]).body, name, map[string]bool{})
	}
	var out []string
	for f := range a.found {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}
