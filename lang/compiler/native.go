// Native parts of the library. What a file below declares is written in Go under the same
// name, with its first letter raised: the declaration is the whole interface, so adding to the
// library takes a type and a Go function and nothing here.
package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var nativeFiles = []string{"bytes.d.ts", "socket.d.ts", "files.d.ts", "time.d.ts", "logic.d.ts", "kernels.d.ts", "testing.d.ts"}

// library is what the prelude in use declares natively; compile reads it.
var library natives

// natives are the names the runtime implements, read from the prelude.
type natives struct {
	functions, constants, types, strings map[string]bool
}

var nativeDeclaration = regexp.MustCompile(`(?m)^ *(?:declare )?(function|const|interface|type) (\w+)`)

// a type that is one of some literals is a string in Go
var literalAlias = regexp.MustCompile(`(?m)^ *type (\w+) =\s*\|?\s*"`)

// readNatives learns them from the prelude, so adding a library function needs no second list.
func readNatives(root string) natives {
	n := natives{map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}}
	for _, file := range nativeFiles {
		src, err := os.ReadFile(filepath.Join(root, "prelude", file))
		if err != nil {
			continue
		}
		text := string(src)
		for _, m := range literalAlias.FindAllStringSubmatch(text, -1) {
			n.strings[m[1]] = true
		}
		for _, m := range nativeDeclaration.FindAllStringSubmatch(text, -1) {
			switch m[1] {
			case "function":
				n.functions[m[2]] = true
			case "const":
				if !strings.HasSuffix(m[2], "Brand") {
					n.constants[m[2]] = true
				}
			case "interface":
				if m[2] != "Reader" && m[2] != "Writer" { // which the compiler knows
					n.types[m[2]] = true
				}
			}
		}
	}
	return n
}

// termFields writes `fields({ a: x, b: y })`: the names are part of the term, so they are
// written out rather than looked for at run time.
func (e *emitter) termFields(n *node, parts *node) (string, *Type) {
	if parts.kind != kObjectLit {
		return e.fail(parts, "write the fields here: fields({ name: term })")
	}
	var out []string
	for _, p := range parts.kids {
		if p.kind != kPropAssign && p.kind != kShorthand {
			return e.fail(p, "name each field of the term; `...` cannot be used here")
		}
		code, _ := e.expr(p.kids[len(p.kids)-1], named(tOpaque, "Term"))
		out = append(out, strconv.Quote(p.kids[0].text)+": "+code)
	}
	return "rt.Fields(map[string]rt.Term{" + strings.Join(out, ", ") + "})", named(tOpaque, "Term")
}

// native writes a call of a library function or method that exists in Go. Its arguments are
// built to the types tsc expects there, and the result is what tsc says it is.
func (e *emitter) native(n *node, goName string, args []*node) (string, *Type) {
	var out []string
	var holds *Type // what a schema among the arguments is of
	for _, a := range args {
		want := simple(tUnknown)
		if s, ok := e.expected(a); ok {
			want = e.resolve(s)
		}
		if a.kind == kArrowFn {
			var params []*Type
			var result *Type
			if want.K == tFunc && !hasParam(want) {
				params = want.Args
				if want.Ret.known() {
					result = want.Ret
				}
			}
			code, _ := e.lambda(a, params, result)
			out = append(out, code)
			continue
		}
		if !want.known() || hasParam(want) {
			want = nil
		}
		code, t := e.expr(a, want)
		e.at = a
		code = e.coerce(code, t, want)
		switch {
		case t.K == tSchema:
			holds = t.elem()
		case holds != nil && (holds.K == tUnion && (t.K == tVariant || t.K == tUnion) || holds.K == tAny && t.K != tAny): // C16.13: also wrap `any` for `known(schema<Int | string>(), 42)`
			code = holds.String() + "(" + code + ")"
		}
		out = append(out, code)
	}
	result := e.checked(n)
	if !result.known() {
		if s, ok := e.expected(n); ok {
			result = e.resolve(s)
		}
	}
	if !result.known() && strings.HasPrefix(e.typeString(e.typeOf(n).ID), "IO<never,") { // it runs until it fails
		result = of(tIO, simple(tUnit))
	}
	return goName + "(" + strings.Join(out, ", ") + ")", e.need(n, result)
}
