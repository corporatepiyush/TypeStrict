// Functions that tail-call each other become one loop with a state, so that mutual
// recursion runs in constant stack, as recursion of a function on itself does.
package main

import (
	"fmt"
	"slices"
	"strings"
)

// member is one function of a mutually recursive group, as a state of their shared loop.
type member struct {
	state  int
	params []string // the loop's variables that hold this function's parameters
}

// tailGroups lists the strongly connected sets of two or more functions under "calls in
// tail position", which have one result type and the same type parameters.
func (e *emitter) tailGroups(functions []*node) (out [][]*node) {
	body := func(d *node) *node { return parts(d.kids[len(d.kids)-1]).body }
	name := func(d *node) string { return d.kids[0].text }
	declared := map[string]*node{}
	for _, f := range functions {
		declared[name(f)] = f
	}
	// who each function calls in tail position, found once: only names it mentions are asked
	calls := map[*node][]*node{}
	for _, from := range functions {
		io := e.env[name(from)].Ret.K == tIO
		for _, to := range mentioned(body(from), declared) {
			if tailCalls(body(from), name(to)) || io && bindsThrough(body(from), []string{name(to)}, false) {
				calls[from] = append(calls[from], to)
			}
		}
	}
	reach := map[*node]map[*node]bool{}
	for _, from := range functions {
		reach[from] = map[*node]bool{}
		todo := []*node{from}
		for i := 0; i < len(todo); i++ {
			for _, to := range calls[todo[i]] {
				if !reach[from][to] {
					reach[from][to] = true
					todo = append(todo, to)
				}
			}
		}
	}
	done := map[*node]bool{}
	for _, f := range functions {
		if done[f] {
			continue
		}
		var group []*node
		for _, g := range functions {
			if f == g || reach[f][g] && reach[g][f] && same(e.env[name(f)].Ret, e.env[name(g)].Ret) && slices.Equal(e.typeParamsOf(f), e.typeParamsOf(g)) {
				group = append(group, g)
				done[g] = true
			}
		}
		if len(group) > 1 {
			out = append(out, group)
		}
	}
	return out
}

// typeParamsOf lists the type parameters a declared function keeps in Go: those its signature names.
func (e *emitter) typeParamsOf(d *node) []string {
	return written(parts(d.kids[len(d.kids)-1]).typeParams, e.env[d.kids[0].text])
}

// mentioned lists, in order of first appearance, the declared functions a body calls.
func mentioned(n *node, declared map[string]*node) (out []*node) {
	seen := map[*node]bool{}
	var visit func(n *node)
	visit = func(n *node) {
		if n.kind == kCall && n.kids[0].kind == kIdentifier {
			if to := declared[n.kids[0].text]; to != nil && !seen[to] {
				seen[to] = true
				out = append(out, to)
			}
		}
		for _, k := range n.kids {
			visit(k)
		}
	}
	visit(n)
	return out
}

// group compiles mutual tail recursion into one loop, so it runs in constant stack.
func (e *emitter) group(functions []*node) {
	var names []string
	for _, d := range functions {
		names = append(names, d.kids[0].text)
	}
	loop := "loop__" + strings.Join(names, "__")
	members := map[string]member{}
	var all, types []string
	for state := range functions {
		name := names[state]
		m := member{state: state}
		for i, t := range e.env[name].Args {
			m.params = append(m.params, fmt.Sprintf("%s__%dp", ident(name), i))
			all = append(all, m.params[i]+" "+t.String())
			types = append(types, t.String())
		}
		members[name] = m
	}
	ret := e.env[names[0]].Ret
	generic := e.typeParamsOf(functions[0])
	e.tparam = e.parameters(generic)
	for _, p := range parts(functions[0].kids[len(functions[0].kids)-1]).typeParams {
		if !slices.Contains(generic, p) {
			e.tparam[p] = simple(tAny)
		}
	}
	defer func() { e.tparam = map[string]*Type{} }()
	looping := ret.K == tIO && slices.ContainsFunc(functions, func(d *node) bool {
		return bindsThrough(parts(d.kids[len(d.kids)-1]).body, names, false)
	})
	var cases strings.Builder
	for state, d := range functions {
		name := names[state]
		a, sig := parts(d.kids[len(d.kids)-1]), e.env[name]
		// C13: bind each mutual cycle member's OWN erased type parameters rather than only functions[0]'s.
		savedTParam := e.tparam
		memberTParam := e.parameters(generic)
		for _, p := range a.typeParams {
			if !slices.Contains(generic, p) {
				memberTParam[p] = simple(tAny)
			}
		}
		e.tparam = memberTParam
		e.scope(func() {
			var body strings.Builder
			for i, p := range a.params {
				// Move each state parameter into a turn-local binding. Clear state slots that
				// can hold collections, pointers, strings, or structs so Stage 2 proves unique
				// ownership and GC can reclaim unused state; pure numeric/bool scalars hold no
				// references or mutable storage so zeroing them is a dead store every turn.
				state := members[name].params[i]
				local := state + "l"
				if needsStateClear(sig.Args[i]) {
					body.WriteString(fmt.Sprintf("%s := %s\n_ = %s\n%s = *new(%s)\n", local, state, local, state, sig.Args[i]))
				} else {
					body.WriteString(fmt.Sprintf("%s := %s\n_ = %s\n", local, state, local))
				}
				body.WriteString(e.bindParam(p, local, sig.Args[i]))
			}
			outer, statements := e.self, e.opt.stmt
			e.self, e.opt.stmt = &selfCall{group: members}, true
			to := toReturn
			if looping {
				to = dest{io: sig.Ret.elem()}
			}
			body.WriteString(e.capture(func() { e.into(a.body, sig.Ret, to) }))
			e.self, e.opt.stmt = outer, statements
			fmt.Fprintf(&cases, "case %d:\n%s", state, body.String())
		})
		e.tparam = savedTParam
	}
	turns := "switch state__s {\n" + cases.String() + "}\n"
	if looping {
		// the loop's variables are copies of the arguments, made when the IO starts
		var state, from, given []string
		for _, p := range all {
			word, typ, _ := strings.Cut(p, " ")
			state, from, given = append(state, word), append(from, word+"0"), append(given, word+"0 "+typ)
		}
		state, from = append(state, "state__s"), append(from, "start__s")
		body := e.loopBody(ret.elem(), state, from, turns)
		fmt.Fprintf(&e.decls, "func %s%s(ctx__ rt.Env, start__s int, %s) %s {\n%s}\n\n", loop, typeList(generic), strings.Join(given, ", "), ret, body)
	} else {
		fmt.Fprintf(&e.decls, "func %s%s(ctx__ rt.Env, state__s int, %s) %s {\nfor {\nrt.Check(ctx__)\n%s}\n}\n\n", loop, typeList(generic), strings.Join(all, ", "), ret, turns)
	}
	// each function keeps its own name, and enters the loop in its own state
	offset := 0
	for state := range functions {
		name := names[state]
		sig := e.env[name]
		var params, passed []string
		for i, t := range sig.Args {
			params = append(params, fmt.Sprintf("a%d %s", i, t))
		}
		for i, t := range types {
			if i >= offset && i < offset+len(sig.Args) {
				passed = append(passed, fmt.Sprintf("a%d", i-offset))
			} else {
				passed = append(passed, "*new("+t+")")
			}
		}
		offset += len(sig.Args)
		fmt.Fprintf(&e.decls, "func %s%s(%s) %s { return %s%s(%s) }\n\n", ident(name), typeList(generic), withContext(params), ret, loop, goArguments(generic),
			strings.Join(slices.Concat([]string{"ctx__", fmt.Sprint(state)}, passed), ", "))
	}
}

// goArguments passes a generic function's own type parameters on.
func goArguments(params []string) string {
	if len(params) == 0 {
		return ""
	}
	return "[" + strings.Join(params, ", ") + "]"
}

// needsStateClear reports whether a mutual-TCO state slot can hold heap pointers or
// collection storage that must be zeroed when moving into a turn-local binding.
func needsStateClear(t *Type) bool {
	if t == nil {
		return true
	}
	switch t.K {
	case tBool, tFloat, tInt, tUnit:
		return false
	default:
		return true
	}
}
