// `Do(function* () { ... })` is one notation for four kinds of block. Which one a block is,
// its steps say, or where they do not, what is expected of it. The compiler decides only
// that, before the last type check, by naming the block `__io`, `__result`, `__option` or
// `__transaction`: from there on each is checked and written as its own form.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// undecidedBlock is the name of a block the compiler has not yet named.
const undecidedBlock = "__"

var blockForms = map[string]bool{"__io": true, "__result": true, "__option": true, "__transaction": true}

// isBlockCall spots a `Do` block whose kind (IO, Result, Option) is not yet known.
func isBlockCall(n *node) bool {
	return n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == undecidedBlock &&
		len(n.kids) == 2 && n.kids[1].kind == kFunctionExpr
}

// stepsOf lists what a block's own `yield*`s step through: not those of blocks inside it.
func stepsOf(n *node, out []*node) []*node {
	if n.kind == kArrowFn || n.kind == kFunctionExpr {
		return out
	}
	if n.kind == kYield && len(n.kids) > 0 {
		out = append(out, n.kids[len(n.kids)-1])
	}
	for _, k := range n.kids {
		out = stepsOf(k, out)
	}
	return out
}

// monad says which kind of step a value of this type is: "io", "transaction", "result",
// "option", or "" for none of them or not yet known.
func (o *operatorPass) monad(t tsType) string {
	if t.ID == 0 {
		return ""
	}
	found := ""
	for _, m := range o.p.members(t) {
		kind := ""
		for _, said := range []string{o.p.typeString(m.ID), o.p.expanded(m.ID)} {
			for part := range strings.SplitSeq(said, " & ") {
				for prefix, k := range map[string]string{"IO<": "io", "STM<": "transaction", "Result<": "result",
					"OkCase<": "result", "ErrCase<": "result", "Option<": "option", "SomeCase<": "option", "NoneCase<": "option"} {
					if strings.HasPrefix(strings.TrimLeft(part, "("), prefix) {
						kind = k
					}
				}
			}
		}
		if kind == "" || found != "" && found != kind {
			return ""
		}
		found = kind
	}
	return found
}

// blocks names every block it can, innermost first, and reports whether it named any.
func (o *operatorPass) blocks(root *node, w *rewriting) bool {
	named := false
	var visit func(n *node)
	visit = func(n *node) {
		for _, k := range n.kids {
			visit(k)
		}
		if !isBlockCall(n) {
			return
		}
		body := n.kids[1].kids[len(n.kids[1].kids)-1]
		steps := stepsOf(body, nil)
		kinds, unknown := map[string]bool{}, false
		if len(steps) > 0 {
			var locations []string
			for _, s := range steps {
				locations = append(locations, fmt.Sprintf("%d.%s", s.index, o.file))
			}
			var types []tsType
			check(json.Unmarshal(o.p.call("getTypeAtLocations", o.p.args(map[string]any{"locations": locations})), &types))
			for _, t := range types {
				if kind := o.monad(t); kind != "" {
					kinds[kind] = true
				} else {
					unknown = true
				}
			}
		}
		var context tsType
		check(json.Unmarshal(o.p.call("getContextualType", o.p.args(map[string]any{"location": fmt.Sprintf("%d.%s", n.index, o.file)})), &context))
		expected := o.monad(context)
		form := ""
		switch {
		case kinds["transaction"]:
			form = "transaction"
		case kinds["io"]:
			form = "io"
		case unknown: // the step not yet typed may be the one that decides
		case kinds["result"] && expected == "io": // a `Result` may be stepped through in `io`
			form = "io"
		case kinds["result"]:
			form = "result"
		case kinds["option"]:
			form = "option"
		default:
			form = expected
		}
		if form != "" {
			callee := n.kids[0]
			from, to := o.shift.original(o.view.skipTrivia(callee.pos)), o.shift.original(callee.end)
			w.edits = append(w.edits, insertion{to, closes, to - from, form})
			named = true
		}
	}
	visit(root)
	return named
}

const undecidedMessage = "nothing says what this `Do` is: it has no step that decides, so give it a type, as in `const x: IO<Int> = Do(...)`"

// undecided reports the blocks left without a name, where the checker found nothing wrong
// inside them: whatever else it says follows from their having no type.
func undecided(p *program, diagnostics []diagnostic) []string {
	if p.tree.root == nil {
		return nil
	}
	c := &ruleChecker{program: p}
	var visit func(n *node)
	visit = func(n *node) {
		for _, k := range n.kids {
			visit(k)
		}
		if !isBlockCall(n) {
			return
		}
		for _, d := range diagnostics {
			if strings.EqualFold(d.FileName, p.path) && d.Pos >= n.pos && d.Pos < n.end && !strings.Contains(d.Text, "Unresolved") {
				return // something in it is wrong, and may be why
			}
		}
		c.fail(n, "%s", undecidedMessage)
	}
	visit(p.tree.root)
	return c.errors
}
