// Guarantees that depend on where something is written, which types cannot see: where a task
// may be started, that no constant is read before it exists, and that a checked type cannot be
// forged.
package main

import (
	"slices"
	"strings"
)

// typeArgument returns the i-th type argument of a node's printed type, when that type is `name<...>`.
func (c *ruleChecker) typeArgument(n *node, name string, i int) (*texpr, string) {
	text := c.typeString(c.typeOf(n).ID)
	t := parseType(text)
	if t.op != "name" || t.name != name || len(t.args) <= i {
		return nil, text
	}
	return t.args[i], text
}

// scopes holds the names of newtypes unique and keeps a task scope where it was opened. What may
// leave a scope, or be stored, is checked by tsc: see prelude/confine.d.ts.
func (c *ruleChecker) scopes(n *node, refinements map[string]bool) {
	if n.kind == kCall && n.kids[0].kind == kIdentifier && (n.kids[0].text == "newtype" || n.kids[0].text == "service") {
		// C11: require `newtype(...)` and `service(...)` to be direct top-level `const`
		// initializers so function-scoped factories cannot mint colliding runtime keys/brands.
		atTop := n.parent != nil && n.parent.kind == kVarDecl &&
			n.parent.parent != nil && n.parent.parent.kind == kVarDeclList &&
			n.parent.parent.parent != nil && n.parent.parent.parent.kind == kVarStmt &&
			n.parent.parent.parent.parent == c.tree.root
		if !atTop {
			c.fail(n, "`%s(...)` must be a top-level `const` declaration", n.kids[0].text)
		}
		wrapper := map[string]string{"newtype": "Newtype", "service": "Service"}[n.kids[0].text]
		if wrapper == "Newtype" && len(callArgs(n)) == 2 {
			wrapper = "Refinement"
		}
		at := 1
		if wrapper == "Service" {
			at = 0
		}
		t, text := c.typeArgument(n, wrapper, at)
		switch {
		case t == nil || t.op != "literal" || !strings.HasPrefix(t.name, `"`):
			c.fail(n, "a newtype or service needs one literal name; this is `%s`", text)
		case t.name == `"Port"`:
			c.fail(n, "the newtype `Port` belongs to the prelude")
		case refinements[t.name]:
			c.fail(n, "%s already names a newtype or service; a second definition could forge it", t.name)
		default:
			refinements[t.name] = true
		}
	}
	if n.kind == kIdentifier && isReference(n) && c.typeString(c.typeOf(n).ID) == "Scope" {
		c.forkOnly(n)
	}
	for _, k := range n.kids {
		if !slices.Contains(typeNodes, k.kind) {
			c.scopes(k, refinements)
		}
	}
}

// forkOnly holds a scope to `scope.fork(work)`, written inside the callback that received it
// and not inside a resource opened there: a task may not outlive what it uses.
func (c *ruleChecker) forkOnly(n *node) {
	access := n.parent
	if access.kind != kPropAccess || access.kids[0] != n || access.kids[1].text != "fork" ||
		access.parent.kind != kCall || access.parent.kids[0] != access {
		c.fail(n, "a scope can only be used as `%s.fork(work)`", n.text)
		return
	}
	for up := n.parent; up != nil; up = up.parent {
		if !isFunction(up) {
			continue
		}
		if binds(up, n.text) {
			return
		}
		if up.kind == kFunctionExpr {
			continue // a do-block runs where it is written
		}
		call := up.parent
		if call.kind != kCall || call.kids[0] == up {
			c.fail(n, "`%s.fork` cannot be stored in a function; fork where the scope is opened", n.text)
			return
		}
		callee := call.kids[0]
		// C11: allow only `IO`/`Option`/`Result` combinator methods (`.andThen`, `.map`,
		// `.recover`, `.mapError`) and `match().case/.when/.else` chains; reject arbitrary
		// method-wrapper escapes (`opener.open((file) => s.fork(...))`), and verify that
		// `scoped`/`forEach`/`parallel` are NOT shadowed by local bindings!
		if callee.kind == kPropAccess {
			m := callee.kids[1].text
			if m == "andThen" || m == "map" || m == "recover" || m == "mapError" || m == "case" || m == "when" || m == "else" {
				recvType := c.typeString(c.typeOf(callee.kids[0]).ID)
				if strings.HasPrefix(recvType, "IO<") || strings.HasPrefix(recvType, "Option<") || strings.HasPrefix(recvType, "Result<") || m == "case" || m == "when" || m == "else" {
					continue
				}
			}
			c.fail(n, "`%s.fork` cannot be used inside a method callback; open a `scoped` there instead", n.text)
			return
		}
		if callee.kind != kIdentifier || (callee.text != "scoped" && callee.text != "forEach" && callee.text != "parallel") {
			name := ""
			if callee.kind == kIdentifier {
				name = callee.text
			}
			c.fail(n, "`%s.fork` cannot be used inside `%s`; open a `scoped` there instead", n.text, name)
			return
		}
		for anc := call.parent; anc != nil; anc = anc.parent {
			if isFunction(anc) && binds(anc, callee.text) {
				c.fail(n, "`%s.fork` cannot be used inside local `%s`; open a `scoped` there instead", n.text, callee.text)
				return
			}
		}
	}
}

// binds reports that a function declares name, as a parameter or a constant.
func binds(fn *node, name string) bool {
	for _, k := range fn.kids {
		if k.kind == kParameter && declares(k.kids[0], name) {
			return true
		}
	}
	body := fn.kids[len(fn.kids)-1]
	if body.kind == kBlock {
		for _, s := range body.kids {
			if s.kind == kVarStmt && declares(s.child(kVarDeclList).child(kVarDecl).kids[0], name) {
				return true
			}
		}
	}
	return false
}

// declares reports that a name or a destructuring pattern introduces name.
func declares(pattern *node, name string) bool {
	if pattern.kind == kIdentifier {
		return pattern.text == name
	}
	return slices.ContainsFunc(pattern.kids, func(element *node) bool {
		return element.kind == kBinding && len(element.kids) > 0 && declares(element.kids[len(element.kids)-1], name)
	})
}

// isReference reports that an identifier reads a value, rather than naming one.
func isReference(n *node) bool {
	up := n.parent
	switch up.kind {
	case kParameter, kBinding:
		return false
	case kVarDecl, kPropAssign:
		return up.kids[0] != n
	case kPropAccess:
		return up.kids[0] == n
	}
	return true
}

// initialised refuses a constant whose value needs, directly or through a function, a
// constant that has not been computed yet.
func (c *ruleChecker) initialised() {
	var order []*node
	index := map[string]int{}
	for _, s := range c.tree.root.kids {
		if s.kind == kVarStmt {
			d := s.child(kVarDeclList).child(kVarDecl)
			index[d.kids[0].text] = len(order)
			order = append(order, d)
		}
	}
	// a dictionary is as good as a function: it holds nothing to be worked out first, and what
	// its functions read is read when they run
	function := func(d *node) bool {
		return d.kids[len(d.kids)-1].kind == kArrowFn || len(d.kids) == 3 && dictionaryShape.MatchString(c.sourceOf(d.kids[1]))
	}
	for at, d := range order {
		if function(d) || d.kids[0].text == "main" { // main runs after every constant
			continue
		}
		visited := map[string]bool{}
		var visit func(n *node)
		visit = func(n *node) {
			if n.kind == kIdentifier && isReference(n) {
				i, top := index[n.text]
				for up := n.parent; top && up != nil; up = up.parent {
					if isFunction(up) && binds(up, n.text) {
						top = false // a local of the same name
					}
				}
				switch {
				case !top || visited[n.text]:
				case function(order[i]):
					visited[n.text] = true
					visit(order[i].kids[len(order[i].kids)-1])
				case i >= at:
					c.fail(d, "`%s` needs `%s`, which has no value yet; declare it first", d.kids[0].text, n.text)
					visited[n.text] = true
				}
			}
			for _, k := range n.kids {
				if !slices.Contains(typeNodes, k.kind) {
					visit(k)
				}
			}
		}
		visit(d.kids[len(d.kids)-1])
	}
}
