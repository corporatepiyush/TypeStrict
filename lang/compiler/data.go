// Inside a generic function `tsc` cannot tell whether `T` is data, so it lets `===` and `show`
// through. The compiler infers the constraint a class would state: a parameter that is compared,
// ordered or shown, here or in a function it is handed to, takes data only, and every caller's
// type is held to it.
package main

import (
	"regexp"
	"strings"
)

// dataRules is what has been seen of the generic functions' parameters, each written "fn.T".
type dataRules struct {
	needs  map[string]string // parameter -> what is done with it
	passed []passing
	given  []giving
}

// passing is one function handing a parameter of its own to another's.
type passing struct{ from, to string }

// giving is one caller's type for a parameter, and where it gave it.
type giving struct {
	to string
	t  *Type
	at *node
}

// localParameter names a type parameter, of a generic function declared inside another, that the
// type of an expression mentions: nothing follows such a parameter to the callers.
func (e *emitter) localParameter(n *node) string {
	said := ""
	for up := n.parent; up != nil; up = up.parent {
		if up.kind != kArrowFn || up.parent.kind == kVarDecl && up.parent.parent.parent.parent.kind == kSourceFile {
			continue
		}
		for _, p := range parts(up).typeParams {
			if said == "" {
				said = e.typeString(e.typeOf(n).ID)
			}
			if regexp.MustCompile(`\b` + regexp.QuoteMeta(p) + `\b`).MatchString(said) {
				return p
			}
		}
	}
	return ""
}

// params lists the type parameters a type mentions.
func params(t *Type, out []string) []string {
	if t == nil {
		return out
	}
	if t.K == tParam {
		out = append(out, t.Name)
	}
	for _, a := range t.Args {
		out = params(a, out)
	}
	return params(t.Ret, out)
}

// needData notes that the function being written does this to a value of this type.
func (e *emitter) needData(t *Type, doing string) {
	if e.current == "" {
		return
	}
	for _, p := range params(t, nil) {
		if key := e.current + "." + p; e.data.needs[key] == "" {
			e.data.needs[key] = doing
		}
	}
}

// gives notes the types a call, or a use as a value, gives a generic function's parameters.
func (e *emitter) gives(at *node, name string, generics []string, bound map[string]*Type) {
	for _, p := range generics {
		t := bound[p]
		if t == nil {
			continue
		}
		to := name + "." + p
		e.data.given = append(e.data.given, giving{to, t, at})
		for _, mine := range params(t, nil) {
			if e.current != "" {
				e.data.passed = append(e.data.passed, passing{e.current + "." + mine, to})
			}
		}
	}
}

// checkData carries each need back to the callers and refuses a type that is not data.
func (e *emitter) checkData() {
	for changed := true; changed; {
		changed = false
		for _, p := range e.data.passed {
			if doing := e.data.needs[p.to]; doing != "" && e.data.needs[p.from] == "" {
				e.data.needs[p.from], changed = doing, true
			}
		}
	}
	for _, g := range e.data.given {
		doing := e.data.needs[g.to]
		if doing == "" || e.isData(g.t, map[string]bool{}) {
			continue
		}
		fn, param, _ := strings.Cut(g.to, ".")
		said := "these cannot be compared"
		if doing == "shows" {
			said = "only data can be shown"
		}
		held := strings.NewReplacer("rt.", "", "[", "<", "]", ">").Replace(g.t.String())
		if g.t.K == tFunc {
			held = "a function"
		}
		e.fail(g.at, "%s: `%s` %s its `%s`, and here that is `%s`, which holds a function, a secret or a handle",
			said, fn, doing, param, held)
	}
}
