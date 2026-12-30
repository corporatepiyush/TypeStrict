// Go output. Values are written as expressions; control flow is written as statements
// into a destination, which is what keeps closures out of the output.
package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Each optimisation can be switched off (OPT=none, or OPT=stmt,fuse) to measure it.
// options is what a compile is asked to do; test has main run the file's tests.
type options struct{ stmt, fuse, loops, refine, report, test bool }

// emitter writes the Go program from the checked syntax tree, gathering the helpers it needs on the way.
type emitter struct {
	spare     []map[string]*Type     // maps of closed scopes, for the next ones
	comparers map[string]bool        // record orderings written, or found impossible
	showers   map[string]bool        // the same for the functions behind `show`
	tops      map[string]*Type       // the signatures of top-level functions, which take the context first
	directIO  map[string]bool        // top-level non-generic IO functions with direct-style `f__run` workers (`OPT-C1`)
	stepped   map[*node]steppedValue // steps already written, inside an expression
	judged    map[*node]bool         // whole numbers already checked against their type
	names     names
	notes     []string // what the optimiser did, when asked to say
	natives   natives
	*program
	reg   *registry
	opt   options
	decls strings.Builder
	// schemas written from types, by Go type, and the statements that build them
	schemas         map[string]*derivedSchema
	built           map[string]string // package variables and functions already declared, by their code
	inits           strings.Builder
	regexes, lexers int
	out             *strings.Builder // statements of the function being written
	env             map[string]*Type
	tparam          map[string]*Type
	errors          []string
	n               int // temporary names
	self            *selfCall
	breaks          string // the label of the fused loop being written, when a step may leave it
	// hoist is true where a statement written now runs exactly when the expression
	// being written would: not in package-level values, not right of && or ||.
	hoist bool
	// at is the expression being written, for messages
	at         *node
	converters map[string]string
	typeParams map[*Type][]string // of generic function signatures
	globals    map[string]*Type   // signatures of specialisations, visible everywhere
	kindFns    map[string]kindFunction
	kindBound  map[string]*Type           // the kinds of the specialisation being written
	monads     map[string]string          // the constant that is each of the program's kinds' dictionary
	stateKinds map[string]*stateMonadSpec // user OwnKind monads proven to satisfy State<S, A> laws
	current    string                     // the top-level function being written
	lastResort bool                       // type arguments may now be read off what is held as `any`
	data       dataRules                  // which type parameters must be data
	queue      []specialisation
	computed   map[string]bool // type names whose meaning only the checker can work out
	values     map[string]bool // top-level value names
}

// selfCall describes the function being written, for tail calls.
type selfCall struct {
	name   string
	params []string
	used   bool
	group  map[string]member // functions that share this loop, when there are several
	state  []string          // for an IO loop: where the next turn's arguments go
}

// names lists the functions a tail call may jump to: itself, or all of a mutually recursive group.
func (s *selfCall) names() []string {
	if s.group == nil {
		return []string{s.name}
	}
	var out []string
	for name := range s.group {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

// has reports whether a call to `name` can become a jump instead of a call.
func (s *selfCall) has(name string) bool {
	_, ok := s.group[name]
	return ok || s.group == nil && name == s.name
}

// dest says where an expression's value goes, so `return`, assignment and IO steps share one path.
type dest struct {
	ret    bool   // return the value
	assign string // assign it to this variable
	io     *Type  // run the IO as the last step of an IO loop; its value type
}

var toReturn = dest{ret: true}

// fail records a compile error in the program's own type names and returns a placeholder to continue.
func (e *emitter) fail(n *node, format string, args ...any) (string, *Type) {
	text := strings.ReplaceAll(fmt.Sprintf(format, args...), "rt.", "") // types as the program names them
	e.errors = append(e.errors, fmt.Sprintf("%s error: %s", e.where(n.pos), text))
	return "nil", simple(tUnknown)
}

var goReserved = []string{"break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough",
	"for", "func", "go", "goto", "if", "import", "interface", "map", "package", "range", "return", "select",
	"struct", "switch", "type", "var", "main", "init", "rt", "any", "true", "false", "nil", "len", "panic",
	"float64", "string", "bool", "append", "min", "max", "make", "cap", "new", "int", "error", "copy", "close",
	"print", "found", "iota", "complex", "real", "imag", "clear", "delete", "recover", "uint", "byte", "rune",
	"uintptr", "int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "float32", "comparable",
	"println", "complex64", "complex128",
	// packages the output may import
	"strings", "debug", "math", "slices", "maps", "runtime", "sync", "time", "os", "fmt", "utf8", "iter"}

// generated names the compiler gives to its own things; a program's name of that form is moved aside.
// integerChoices is a type written as whole numbers to choose between.
var integerChoices = regexp.MustCompile(`^\s*\|?\s*-?\d+(\s*\|\s*-?\d+)*\s*$`)

var generated = regexp.MustCompile(`^(t|record)\d+$`)

// ident renames a program's name that Go or the generator already uses.
// dollar stands in Go for `$`, which its names cannot hold: a letter a program is unlikely to write.
const dollar = "ǂ"

// ident is the Go spelling of a name of the program.
func ident(s string) string {
	s = strings.ReplaceAll(s, "$", dollar)
	if slices.Contains(goReserved, s) {
		return s + "_"
	}
	if generated.MatchString(s) {
		return s + "__u"
	}
	return s
}

// exported gives a record field its Go name, keeping names that differ only in case distinct
// and deterministically hex-mangling any non-identifier bytes so quoted TS property keys
// can never inject Go tokens or break syntax (`C2`).
func exported(s string) string {
	if s == "" {
		return s
	}
	s = strings.ReplaceAll(s, "$", dollar)
	needsMangle := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		isASCIIIdent := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
		// Allow our single UTF-8 `dollar` rune ("ǂ" = 0xC7 0x82); mangle everything else non-ident.
		if !isASCIIIdent && !(i+len(dollar) <= len(s) && s[i:i+len(dollar)] == dollar) {
			needsMangle = true
			break
		}
		if i+len(dollar) <= len(s) && s[i:i+len(dollar)] == dollar {
			i += len(dollar) - 1
		}
	}
	if needsMangle {
		var b strings.Builder
		b.WriteString("U__")
		for i := 0; i < len(s); i++ {
			c := s[i]
			if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
				b.WriteByte(c)
			} else {
				fmt.Fprintf(&b, "_x%02x", c)
			}
		}
		return b.String()
	}
	// `value` and `Value` are different fields; a program's names cannot contain `__`.
	if c := s[0]; c < 'a' || c > 'z' {
		return "U__" + s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// temp makes a fresh local name.
func (e *emitter) temp() string { e.n++; return "t" + strconv.Itoa(e.n) }

// line writes one line of Go.
func (e *emitter) line(format string, args ...any) { fmt.Fprintf(e.out, format+"\n", args...) }

// capture runs f and returns the statements it wrote.
func (e *emitter) capture(f func()) string {
	saved, hoist := e.out, e.hoist
	var b strings.Builder
	e.out, e.hoist = &b, true
	f()
	e.out, e.hoist = saved, hoist
	return b.String()
}

// scope runs f with its own variable bindings, so inner names do not leak out.
func (e *emitter) scope(f func()) {
	saved := e.env
	// a scope's map dies with it, so the next scope takes it rather than making one
	var inner map[string]*Type
	if last := len(e.spare) - 1; last >= 0 {
		inner, e.spare = e.spare[last], e.spare[:last]
	} else {
		inner = make(map[string]*Type, len(saved))
	}
	maps.Copy(inner, saved)
	e.env = inner
	f()
	e.env = saved
	clear(inner)
	e.spare = append(e.spare, inner)
}

// ---- types from the checker and from annotations ----

// resolve turns a written type into the emitter's type, with the current type parameters.
func (e *emitter) resolve(s string) *Type { return e.reg.resolve(parseType(s), e.tparam) }

// annotation reads a declared type, asking the checker when it is computed by type-level code.
func (e *emitter) annotation(n *node) *Type {
	defer e.reg.asWritten()()
	source := e.sourceOf(n)
	if integerChoices.MatchString(source) {
		return intType
	}
	if e.mentionsComputed(source) || slices.Contains(lex(source), "extends") { // named, or written in place
		// worked out from a type parameter, it differs from call to call: Go holds it as `any`
		if slices.ContainsFunc(lex(source), func(word string) bool { t := e.tparam[word]; return t != nil && t.K != tKind }) {
			return simple(tAny)
		}
		return e.resolve(e.expanded(e.typeOf(n).ID))
	}
	return e.resolve(source)
}

// checked is the type the TypeScript checker gave a node.
func (e *emitter) checked(n *node) *Type { return e.resolve(e.printed(e.typeOf(n).ID)) }

// printed is the checker's text for a type, with a computed type written out.
func (e *emitter) printed(id int) string {
	s := e.typeString(id)
	if e.mentionsComputed(s) {
		return e.expanded(id)
	}
	return s
}

// mentionsComputed reports a type that only the checker can work out, such as a conditional type.
func (e *emitter) mentionsComputed(source string) bool {
	return len(e.computed) > 0 && slices.ContainsFunc(lex(source), func(word string) bool { return e.computed[word] })
}

// choose returns want if it is complete, else what the checker says about the node.
func (e *emitter) choose(n *node, want *Type) *Type {
	if want.known() && want.K != tAny {
		return want
	}
	t := e.checked(n)
	if !t.known() {
		if s, ok := e.expected(n); ok {
			if c := e.resolve(s); c.known() {
				return c
			}
		}
		if want.known() {
			return want
		}
	}
	return t
}

// coerce adapts a value of type got to a place that expects want.
func (e *emitter) coerce(code string, got, want *Type) string {
	if want == nil || got == nil || same(got, want) {
		return code
	}
	switch {
	case (got.K == tOrd && want.K == tEq) || got.K == tRecord && (want.K == tEq || want.K == tShow):
		field := map[kind]string{tEq: "Equals", tShow: "Show"}[want.K]
		return want.String() + "{" + field + ": " + code + "." + field + "}"
	case got.K == tAny && want.known() && want.K != tAny:
		return code + ".(" + want.String() + ")"
	case got.K == tDerived && (want.K == tOrd || want.K == tEq || want.K == tShow):
		if want.K == tOrd {
			return code + ".Ord()" // which keeps the direct comparison
		}
		fields := map[kind]string{tEq: "Equals: %[1]s.Equals", tShow: "Show: %[1]s.Show"}
		return want.String() + "{" + fmt.Sprintf(fields[want.K], code) + "}"
	}
	// an effect that never gives a value stands for one of any kind: only its failing remains
	if got.K == tIO && want.K == tIO && got.elem().K == tNever && want.elem().known() && !hasParam(want) && want.elem().K != tNever && want.elem().K != tUnit {
		return "rt.Retype[" + want.elem().String() + "](" + code + ")"
	}
	if got.K == tVariant && want.K == tUnion && e.isCaseOf(got.Name, want.Name) {
		return code // Go converts a case to its own union by itself
	}
	// from a type held over `any` to the one the caller knows it has
	if hasAny(got) && got.K == want.K && !hasAny(want) && want.known() && !hasParam(want) {
		if fn, ok := e.converter(got, want); ok {
			return fn + "(" + code + ")"
		}
	}
	// between a function and the form of it held over `any`: the adapter is written in place,
	// where a type parameter can be named
	if got.K == tFunc && want.K == tFunc && (hasAny(got) || hasAny(want)) {
		if adapted, ok := adapt(code, got, want); ok {
			return adapted
		}
	}
	if !vague(got) && want.K != tAny && want.K != tUnknown && !hasParam(got) && !hasParam(want) {
		if fn, ok := e.converter(got, want); ok {
			return fn + "(" + code + ")"
		}
		opaque := []kind{tIO, tSTM, tFiber, tChannel, tRef, tOpaque}
		if slices.Contains(opaque, got.K) && shaped(want) {
			e.fail(e.at, "a library value cannot stand where the record `%s` is expected", want)
		}
		if shaped(got) && shaped(want) || got.K == want.K && (got.K == tDict || got.K == tRef || got.K == tChannel) {
			e.fail(e.at, "a `%s` cannot stand where a `%s` is expected: build the value in that shape", got, want)
		}
	}
	return code
}

// adapt rewraps a value between its own type and the one held over `any`, without a helper.
func adapt(code string, got, want *Type) (string, bool) {
	switch {
	case same(got, want), want.K == tAny:
		return code, true
	case got.K == tAny:
		return code + ".(" + want.String() + ")", true
	case got.K != tFunc || want.K != tFunc || len(got.Args) != len(want.Args):
		return "", false
	}
	var params, args []string
	depth := strings.Count(code, "f__")
	for i := range want.Args {
		name := fmt.Sprintf("a%d_%d__", depth, i)
		a, ok := adapt(name, want.Args[i], got.Args[i])
		if !ok {
			return "", false
		}
		params = append(params, name+" "+want.Args[i].String())
		args = append(args, a)
	}
	result, ok := adapt("f__("+strings.Join(args, ", ")+")", got.Ret, want.Ret)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("func(f__ %s) %s {\nreturn func(%s) %s { return %s }\n}(%s)", got, want,
		strings.Join(params, ", "), want.Ret, result, code), true
}

// isCaseOf reports whether a variant belongs to a sum type, so it converts without a runtime test.
func (e *emitter) isCaseOf(variantName, unionName string) bool {
	u := e.unionByName(unionName)
	return u != nil && slices.ContainsFunc(u.variants, func(v *variant) bool { return v.goName == variantName })
}

// shaped tells types that need their own Go declaration.
func shaped(t *Type) bool { return t.K == tRecord || t.K == tUnion || t.K == tVariant }

// ---- declarations ----

// declareType turns a `type` declaration into a record, a sum type or an alias.
func (e *emitter) declareType(decl *node) {
	var name string
	var params []string
	var body *node
	for _, k := range decl.kids {
		switch {
		case k.kind == kIdentifier && name == "":
			name = k.text
		case k.kind == 169:
			params = append(params, k.kids[0].text)
		case k.kind != kExport:
			body = k
		}
	}
	e.reg.own[name] = true
	// A type over a Kind has no Go form of its own: each use is written out where it stands.
	if slices.ContainsFunc(decl.kids, func(k *node) bool {
		return k.kind == kTypeParam && len(k.kids) > 1 && e.sourceOf(k.kids[1]) == "Kind"
	}) {
		e.computed[name] = true
		return
	}
	members := e.cases(body, 0)
	// A type holding itself at a larger one, `Nest<List<T>>` inside `Nest<T>`, would be a new
	// Go type at every step: it has no parameters in Go, and holds those parts as `any`
	var loose []string
	if len(params) > 0 && growsType(name, e.sourceOf(body), params) {
		loose, params = params, nil
	}
	by, told := discriminant(members), ""
	tagged := func(m *node) string {
		if m.kind != kTypeLiteral {
			return ""
		}
		for _, p := range m.kids {
			parts := p.kids
			for len(parts) > 0 && parts[0].kind == kReadonlyKw {
				parts = parts[1:]
			}
			if len(parts) == 2 && parts[0].text == by && parts[1].kind == kLiteralType {
				text, kind, _ := constantText(parts[1].kids[0])
				if kind != "string" {
					told = kind
				}
				return text
			}
		}
		return ""
	}
	switch {
	case tagged(members[0]) != "":
		u := &union{name: e.typeName(name), params: params, loose: loose}
		if by != "tag" {
			u.by = by
		}
		defer func() { u.told = told }()
		e.reg.unions[name] = u
		for _, m := range members {
			tag := tagged(m)
			if tag == "" {
				e.fail(m, "every member of a union needs a literal `tag`")
				return
			}
			u.variants = append(u.variants, &variant{tag: tag, goName: u.name + "__" + goWord(tag)})
		}
	case body.kind == kTypeLiteral:
		e.reg.records[name] = &record{name: e.typeName(name), params: params, loose: loose, alias: true}
		e.reg.order = append(e.reg.order, name)
	case body.kind == kTupleType && len(params) > 0: // one Go type for it, as a record has
		e.reg.records[name] = &record{name: e.typeName(name), params: params, loose: loose, alias: true}
		e.reg.order = append(e.reg.order, name)
	case body.kind == 195 || body.kind == 200 || body.kind == 201 || body.kind == 187 || body.kind == 199:
		e.computed[name] = true // conditional, indexed, mapped, typeof, keyof
	case len(params) > 0 && body.kind == kFunctionType: // `type Parser<A> = (input: string) => ...`
		e.reg.generic[name] = alias{params, e.sourceOf(body)}
	case len(params) > 0: // a generic name for something else, such as `IO<A, FileError, "fs">`
		e.computed[name] = true
		e.reg.generic[name] = alias{params, e.sourceOf(body)}
	default:
		source := e.sourceOf(body)
		// `1 | 2 | 3` is made of integers: said here, where the point a float is written with
		// still shows, which the checker's own printing of a literal drops
		if integerChoices.MatchString(source) {
			source = "Int"
		}
		e.reg.aliases[name] = source
	}
}

// fillType resolves fields once every type name is known.
func (e *emitter) fillType(decl *node) {
	var name string
	var body *node
	for _, k := range decl.kids {
		switch {
		case k.kind == kIdentifier && name == "":
			name = k.text
		case k.kind != kExport && k.kind != 169:
			body = k
		}
	}
	told := "" // a record has no telling field: one named `tag` is a field like any other
	if u := e.reg.unions[name]; u != nil {
		told = u.disc()
	}
	fields := func(lit *node, params, loose []string) (out []field) {
		scope := map[string]*Type{}
		for _, p := range params {
			scope[p] = named(tParam, p)
		}
		for _, p := range loose {
			scope[p] = simple(tAny)
		}
		for _, prop := range lit.kids {
			parts := prop.kids
			for len(parts) > 0 && parts[0].kind == kReadonlyKw {
				parts = parts[1:]
			}
			if parts[0].text != told {
				written := e.reg.asWritten()
				t := e.reg.resolve(parseType(e.sourceOf(parts[1])), scope)
				written()
				if e.mentionsComputed(e.sourceOf(parts[1])) {
					t = e.annotation(parts[1])
				}
				out = append(out, field{parts[0].text, t})
			}
		}
		return out
	}
	if u, ok := e.reg.unions[name]; ok {
		members := e.cases(body, 0)
		for i, m := range members {
			u.variants[i].fields = fields(m, u.params, u.loose)
		}
	} else if rec, ok := e.reg.records[name]; ok && body.kind == kTupleType {
		// its parts are fields named by their places
		scope := map[string]*Type{}
		for _, p := range rec.params {
			scope[p] = named(tParam, p)
		}
		for _, p := range rec.loose {
			scope[p] = simple(tAny)
		}
		rec.fields = nil
		for i, part := range body.kids {
			done := e.reg.asWritten()
			rec.fields = append(rec.fields, field{strconv.Itoa(i), e.reg.resolve(parseType(e.sourceOf(part)), scope)})
			done()
		}
	} else if ok {
		rec.fields = fields(body, rec.params, rec.loose)
	}
}

// typeName keeps a type and a value of the same name apart: Go has one namespace.
func (e *emitter) typeName(name string) string {
	if e.values[name] {
		return name + "__T"
	}
	return ident(name)
}

var oddRune = regexp.MustCompile(`[^A-Za-z0-9]`)

// constantText is how a constant that tells cases apart is written, and what kind it is.
func constantText(n *node) (text, kind string, ok bool) {
	switch n.kind {
	case kString:
		return n.text, "string", true
	case kTrue:
		return "true", "bool", true
	case kFalse:
		return "false", "bool", true
	case kNumber, kWhole:
		return n.text, "int", true
	}
	return "", "", false
}

// cases lists the members of a union as written, with a member that names another union of
// the program replaced by that one's members: `type Z = X | { tag: "c" }`.
func (e *emitter) cases(body *node, depth int) []*node {
	if body.kind != kUnionType {
		return []*node{body}
	}
	var out []*node
	for _, m := range body.kids {
		if inner := e.unionNamed(m); inner != nil && depth < 8 {
			out = append(out, e.cases(inner, depth+1)...)
			continue
		}
		out = append(out, m)
	}
	// only if every case is then written out: else it is a union of other things, left as it is
	if slices.ContainsFunc(out, func(m *node) bool { return m.kind != kTypeLiteral }) {
		return body.kids
	}
	return out
}

// unionNamed is the body of the program's union a type reference names, if it names one that
// takes no arguments.
func (e *emitter) unionNamed(n *node) *node {
	name := e.sourceOf(n)
	for _, s := range e.tree.root.kids {
		if s.kind != kTypeAlias {
			continue
		}
		var declared string
		var body *node
		generic := false
		for _, k := range s.kids {
			switch {
			case k.kind == kIdentifier && declared == "":
				declared = k.text
			case k.kind == kTypeParam:
				generic = true
			case k.kind != kExport:
				body = k
			}
		}
		if declared == name && !generic && body != nil && body.kind == kUnionType {
			return body
		}
	}
	return nil
}

// goWord makes any tag spelling usable inside a Go name.
func goWord(s string) string {
	return oddRune.ReplaceAllStringFunc(s, func(r string) string { return fmt.Sprintf("_x%x", []rune(r)[0]) })
}

// typeList writes Go's generic parameter list.
func typeList(params []string) string {
	if len(params) == 0 {
		return ""
	}
	return "[" + strings.Join(params, ", ") + " any]"
}

// typeDecls writes the Go declarations of every record and sum type the program used.
func (e *emitter) typeDecls() string {
	var b strings.Builder
	var names []string
	for name, u := range e.reg.unions {
		if !u.builtin {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		u := e.reg.unions[name]
		if u.nilLeaf {
			// OPT-C8: 2-variant recursive ADT specialized to a single 8-byte pointer `*U__node`
			// where nil represents the 0-field empty/leaf variant (0 allocs, 2x smaller nodes,
			// 1-cycle nil branch instead of interface type switch).
			fmt.Fprintf(&b, "// [stage1:nil-leaf-adt] 2-variant recursive ADT specialized to *%s (nil=%q, 0 alloc for empty leaves)\n", u.payloadVar.goName, u.emptyVar.tag)
			fmt.Fprintf(&b, "type %s = *%s\n\n", u.name, u.payloadVar.goName)
			fmt.Fprintf(&b, "type %s struct {\n", u.payloadVar.goName)
			for _, f := range u.payloadVar.fields {
				fmt.Fprintf(&b, "%s %s %s\n", exported(f.ts), f.typ, structTag(f.ts))
			}
			fmt.Fprintf(&b, "}\n\n")
			fmt.Fprintf(&b, "func (v *%s) Tag__() string {\nif v == nil {\nreturn %q\n}\nreturn %q\n}\n\n", u.payloadVar.goName, u.emptyVar.tag, u.payloadVar.tag)
			fmt.Fprintf(&b, "func (v *%s) Rank__() int {\nif v == nil {\nreturn %d\n}\nreturn %d\n}\n\n", u.payloadVar.goName, u.emptyRank, u.payloadRank)
			continue
		}
		args := ""
		if len(u.params) > 0 {
			args = "[" + strings.Join(u.params, ", ") + "]"
		}
		marker := "is" + exported(u.name) + "(" + strings.Join(u.params, ", ") + ")"
		fmt.Fprintf(&b, "type %s%s interface{ %s; Tag__() string }\n\n", u.name, typeList(u.params), marker)
		for rank, v := range u.variants {
			// the order of the cases as declared, for a comparison that only sees their shape
			fmt.Fprintf(&b, "func (%s%s) Rank__() int { return %d }\n\n", v.goName, args, rank)
			fmt.Fprintf(&b, "type %s%s struct {\n", v.goName, typeList(u.params))
			for _, f := range v.fields {
				fmt.Fprintf(&b, "%s %s %s\n", exported(f.ts), f.typ, structTag(f.ts))
			}
			fmt.Fprintf(&b, "}\n\nfunc (%s%s) %s {}\n\n", v.goName, args, marker)
			fmt.Fprintf(&b, "func (%s%s) Tag__() string { return %q }\n\n", v.goName, args, v.tag)
			if u.by != "" {
				fmt.Fprintf(&b, "func (%s%s) By__() string { return %q }\n\n", v.goName, args, u.by)
			}
		}
	}
	for _, name := range e.reg.order {
		rec := e.reg.records[name]
		name := rec.name
		if e.reg.boxed[name] {
			args := ""
			if len(rec.params) > 0 {
				args = "[" + strings.Join(rec.params, ", ") + "]"
			}
			fmt.Fprintf(&b, "type %s%s = *%s%s%s\n\n", name, typeList(rec.params), name, box, args)
			name += box
		}
		fmt.Fprintf(&b, "type %s%s struct {\n", name, typeList(rec.params))
		for _, f := range rec.fields {
			fmt.Fprintf(&b, "%s %s %s\n", exported(f.ts), f.typ, structTag(f.ts))
		}
		b.WriteString("}\n\n")
	}
	return b.String()
}

// ---- functions ----

// arrow is a function's parts: type parameters, parameters, result and body.
type arrow struct {
	typeParams []string
	params     []*node
	result     *node
	body       *node
}

// parts takes a function node apart.
func parts(fn *node) (a arrow) {
	a.body = fn.kids[len(fn.kids)-1]
	for i, k := range fn.kids {
		switch k.kind {
		case 169:
			a.typeParams = append(a.typeParams, k.kids[0].text)
		case kParameter:
			a.params = append(a.params, k)
		case kArrow:
			if i > 0 && fn.kids[i-1].kind != kParameter && fn.kids[i-1].kind != 169 {
				a.result = fn.kids[i-1]
			}
		}
	}
	return a
}

// signature works out a function's type without compiling its body, so calls may come before it.
func (e *emitter) signature(fn *node) *Type {
	a := parts(fn)
	saved := e.tparam
	e.tparam = e.parameters(a.typeParams)
	a.typeParams = slices.DeleteFunc(a.typeParams, func(p string) bool { return e.kindBound[p] != nil })
	t := &Type{K: tFunc}
	if a.result != nil {
		t.Ret = e.annotation(a.result)
	} else {
		t.Ret = e.checked(a.body)
	}
	for _, p := range a.params {
		if len(p.kids) < 2 { // the constant's type says it
			t.Args = append(t.Args, e.checked(p.kids[0]))
			continue
		}
		t.Args = append(t.Args, e.annotation(p.kids[len(p.kids)-1]))
	}
	a.typeParams = written(a.typeParams, t)
	if len(a.typeParams) > 0 {
		e.typeParams[t] = a.typeParams
	}
	e.tparam = saved
	return t
}

// written keeps the type parameters that are still there in Go. One that only names an error
// or an effect is erased with them, and Go could not be told what it is.
func written(params []string, signature *Type) []string {
	var mentioned func(t *Type, name string) bool
	mentioned = func(t *Type, name string) bool {
		if t == nil {
			return false
		}
		return t.K == tParam && t.Name == name || mentioned(t.Ret, name) ||
			slices.ContainsFunc(t.Args, func(a *Type) bool { return mentioned(a, name) })
	}
	return slices.DeleteFunc(slices.Clone(params), func(p string) bool { return !mentioned(signature, p) })
}

// parameters maps type parameter names to types, keeping those bound to a specific kind.
func (e *emitter) parameters(names []string) map[string]*Type {
	out := map[string]*Type{}
	for _, p := range names {
		if k := e.kindBound[p]; k != nil {
			out[p] = k
		} else {
			out[p] = named(tParam, p)
		}
	}
	return out
}

// tcoParam returns the loop-carried Go parameter name for a tail-recursive function's
// parameter. A TypeScript parameter named `ctx` would otherwise become `ctx__` and
// collide with the implicit `ctx__ rt.Env` cancellation/context parameter; a blank `_`
// parameter gets a unique `skip<idx>__` slot so multiple `_` params never collide (`C16.9`).
func tcoParam(p string, idx int) string {
	if p == "_" {
		return fmt.Sprintf("skip%d__", idx)
	}
	if p == "ctx" {
		return "ctx__p"
	}
	return p + "__"
}

// function writes a named top-level function.
func (e *emitter) function(name string, fn *node) {
	outerName := e.current
	e.current = name
	defer func() { e.current = outerName }()
	a := parts(fn)
	sig := e.env[name]
	e.tparam = e.parameters(a.typeParams)
	a.typeParams = slices.DeleteFunc(a.typeParams, func(p string) bool { return e.kindBound[p] != nil })
	for _, p := range a.typeParams {
		if ident(p) != p {
			e.fail(fn, "a type parameter cannot be named `%s`: the Go this becomes uses that name", p)
		}
	}
	kept := written(a.typeParams, sig)
	for _, p := range a.typeParams { // one that was erased is `any` where the body names it
		if !slices.Contains(kept, p) {
			e.tparam[p] = simple(tAny)
		}
	}
	a.typeParams = kept
	defer func() { e.tparam = map[string]*Type{} }()
	// OPT-C1: emit direct-style `f__run` worker + thin `f` wrapper for eligible top-level IO functions.
	if len(a.typeParams) == 0 && e.directIO[name] {
		e.emitDirectIO(name, fn, a, sig)
		return
	}
	var params []string
	self := &selfCall{name: name}
	e.scope(func() {
		var unpack strings.Builder
		for i, p := range a.params {
			pname, statements := e.parameter(p, sig.Args[i])
			unpack.WriteString(statements)
			self.params = append(self.params, pname)
			params = append(params, pname+" "+sig.Args[i].String())
		}
		outer, statements := e.self, e.opt.stmt
		if tailCalls(a.body, name) {
			e.self, e.opt.stmt = self, true
		}
		looping := sig.Ret.K == tIO && bindsThrough(a.body, []string{name}, false)
		var turns string
		if looping {
			for i, p := range self.params {
				self.state = append(self.state, tcoParam(p, i)+"l")
			}
			e.self, e.opt.stmt = self, true
			turns = e.capture(func() { e.step(a.body, dest{io: sig.Ret.elem()}) })
		}
		body := ""
		if !looping {
			body = unpack.String() + e.capture(func() { e.into(a.body, sig.Ret, toReturn) })
		}
		e.self, e.opt.stmt = outer, statements
		switch {
		case looping:
			var from []string
			var copies strings.Builder
			for i, p := range self.params {
				tp := tcoParam(p, i)
				params[i] = tp + " " + sig.Args[i].String()
				from = append(from, tp)
				if p == "_" {
					fmt.Fprintf(&copies, "_ = %s\n", self.state[i])
				} else {
					fmt.Fprintf(&copies, "%s := %s\n_ = %s\n", p, self.state[i], p)
				}
			}
			body = e.loopBody(sig.Ret.elem(), self.state, from, copies.String()+unpack.String()+turns)
		case self.used:
			// The parameters become the loop's state; each round gets fresh copies,
			// so a closure made in one round keeps that round's values.
			for i := range params {
				params[i] = tcoParam(self.params[i], i) + " " + sig.Args[i].String()
			}
			var copies strings.Builder
			for i, p := range self.params {
				if p == "_" {
					fmt.Fprintf(&copies, "_ = %s\n", tcoParam(p, i))
				} else {
					fmt.Fprintf(&copies, "%s := %s\n_ = %s\n", p, tcoParam(p, i), p)
				}
			}
			body = "for {\nrt.Check(ctx__)\n" + copies.String() + body + "}\n"
		}
		fmt.Fprintf(&e.decls, "func %s%s(%s) %s {\n%s}\n\n", ident(name), typeList(a.typeParams), withContext(params), sig.Ret, body)
	})
}

// lambda writes a function value. args are the parameter types the caller will pass;
// ret is the result type if it is known.
func (e *emitter) lambda(fn *node, args []*Type, ret *Type) (string, *Type) {
	if fn.kind != kArrowFn {
		code, t := e.expr(fn, &Type{K: tFunc, Args: args, Ret: ret})
		// a function over `any`, such as one another function returned, is adapted to what it
		// will be given here
		if t.K == tFunc && len(t.Args) == len(args) && slices.ContainsFunc(t.Args, hasAny) && !slices.ContainsFunc(args, hasAny) {
			wanted := &Type{K: tFunc, Args: args, Ret: t.Ret}
			if ret.known() && !hasParam(ret) {
				wanted.Ret = ret
			}
			return e.coerce(code, t, wanted), wanted
		}
		return code, t
	}
	a := parts(fn)
	if len(a.typeParams) > 0 { // its own parameters are `any` while it is written
		saved := e.tparam
		e.tparam = maps.Clone(saved)
		for _, p := range a.typeParams {
			e.tparam[p] = simple(tAny)
		}
		defer func() { e.tparam = saved }()
	}
	var params []string
	var types []*Type
	var code string
	var result *Type
	outer := e.self
	e.self = nil
	e.scope(func() {
		var unpack strings.Builder
		for i, p := range a.params {
			var t *Type
			switch {
			case len(p.kids) > 1:
				t = e.annotation(p.kids[len(p.kids)-1])
			case i < len(args) && args[i].known():
				t = args[i]
				// held over `any` by the caller, but the checker knows what it is here: the
				// function is written for that, and adapted where it is handed over
				if c := e.checked(p.kids[0]); t.K == tAny && c.known() && !vague(c) && !hasParam(c) {
					t = c
				}
			default:
				t = e.choose(p.kids[0], nil)
			}
			pname, statements := e.parameter(p, t)
			unpack.WriteString(statements)
			types = append(types, t)
			params = append(params, pname+" "+t.String())
		}
		for i := len(a.params); i < len(args); i++ {
			types = append(types, args[i])
			params = append(params, "_ "+args[i].String())
		}
		result = ret
		if a.result != nil {
			result = e.annotation(a.result)
			if len(a.typeParams) > 0 {
				// over its parameters first, then each as `any`: the signature is made so, and
				// `[A, A]` written with `any` outright would be another Go type
				anyOf := e.tparam
				e.tparam = maps.Clone(anyOf)
				anys := make([]*Type, len(a.typeParams))
				for i, p := range a.typeParams {
					e.tparam[p], anys[i] = named(tParam, p), simple(tAny)
				}
				result = substitute(e.annotation(a.result), a.typeParams, anys)
				e.tparam = anyOf
			}
		}
		if !result.known() {
			result = e.bodyType(a.body)
		}
		// The checker may print a computed type by its alias. The code the compiler
		// writes for the body has a precise type, so prefer that.
		// (where `any` is what the caller holds it as, the function has to give `any`)
		// (and a written result over its own parameters is `any` there on purpose)
		if held := ret != nil && ret.K == tAny || len(a.typeParams) > 0 && a.result != nil; (!result.known() || vague(result) && !held) && a.body.kind != kBlock {
			var value string
			before := e.capture(func() { value, result = e.expr(a.body, nil) })
			code = unpack.String() + before + "return " + value + "\n"
			return
		}
		code = unpack.String() + e.capture(func() { e.into(a.body, result, toReturn) })
	})
	e.self = outer
	return fmt.Sprintf("func(%s) %s {\n%s}", strings.Join(params, ", "), result, code), &Type{K: tFunc, Args: types, Ret: result}
}

// bodyType finds what a function body yields, by asking the checker about its result.
func (e *emitter) bodyType(body *node) *Type {
	if body.kind == kBlock {
		for _, s := range body.kids {
			if s.kind == kVarStmt {
				d := s.child(kVarDeclList).child(kVarDecl)
				if d.kids[0].kind == kIdentifier {
					e.env[d.kids[0].text] = e.checked(d.kids[0])
					continue
				}
				for _, element := range d.kids[0].kids {
					if len(element.kids) == 0 {
						continue
					}
					if name := element.kids[len(element.kids)-1]; name.kind == kIdentifier {
						e.env[name.text] = e.checked(name)
					}
				}
			}
			if s.kind == kReturn {
				return e.choose(s.kids[0], nil)
			}
		}
	}
	return e.choose(body, nil)
}

// ---- statements ----

// deliver writes a finished value to wherever the surrounding code wants it.
func (e *emitter) deliver(code string, d dest) {
	switch {
	case d.ret:
		e.line("return %s", code)
	case d.assign != "":
		e.line("%s = %s", d.assign, code)
	default:
		e.line("_ = %s", code)
	}
}

// into writes n as statements that deliver its value to d.
func (e *emitter) into(n *node, want *Type, d dest) {
	if d.io != nil {
		if d.assign != "" {
			e.runBranches(n, d.io, d.assign)
		} else if e.self != nil {
			e.step(n, d)
		} else {
			e.intoDirectIO(n, d.io)
		}
		return
	}
	switch n.kind {
	case kBlock:
		if keep, then, other, choice := sunk(n.kids); choice != nil && want.known() {
			e.scope(func() { e.branches(keep, then, other, choice, want, d) })
			return
		}
		e.scope(func() {
			for _, s := range n.kids {
				switch s.kind {
				case kVarStmt:
					e.local(s)
				case kReturn:
					e.into(s.kids[0], want, d)
				case kExprStmt:
					call := s.kids[0]
					if call.kind == kCall && call.kids[0].text == "ignore" {
						code, _ := e.expr(call.kids[len(call.kids)-1], nil)
						e.line("_ = %s", code)
						continue
					}
					e.fail(s, "a block holds `const` and `return`")
				case kTypeAlias:
					e.fail(s, "a type is declared at the top level, not inside a block")
				default:
					e.fail(s, "a block holds `const` and `return`")
				}
			}
		})
		return
	case kParen:
		e.into(n.kids[0], want, d)
		return
	case kConditional:
		if e.opt.stmt {
			if !want.known() {
				want = e.choose(n, want)
			}
			cond, _ := e.expr(n.kids[0], simple(tBool))
			e.line("if %s {", cond)
			e.scope(func() { e.into(n.kids[2], want, d) })
			e.line("} else {")
			e.scope(func() { e.into(n.kids[4], want, d) })
			e.line("}")
			return
		}
	case kCall:
		callee := n.kids[0]
		if form, ok := failing(callee); ok && e.self != nil && d.ret && slices.ContainsFunc(e.self.names(), func(name string) bool { return tailCalls(n, name) }) {
			e.inline(n, form, want)
			return
		}
		if callee.kind == kIdentifier && callee.text == "match" && e.env["match"] == nil && e.opt.stmt {
			e.match(n, want, d)
			return
		}
		if value, arms, ok := chain(n); ok && (d.ret || d.assign != "") && e.opt.stmt {
			if !want.known() {
				want = e.choose(n, want)
			}
			e.chooseArms(value, arms, func(p arrow) { e.into(p.body, want, d) })
			return
		}
		// C13: require e.isTop(callee.text) so calling a shadowed parameter `g(n)` never
		// jumps into a mutual/single tail-call loop for top-level `g`!
		if e.self != nil && d.ret && callee.kind == kIdentifier && e.self.has(callee.text) && e.isTop(callee.text) {
			e.tailCall(n)
			return
		}
	}
	code, got := e.expr(n, want)
	e.deliver(e.coerce(code, got, want), d)
}

// isControlFlow reports an expression that `e.into` lowers to plain Go `if`/`switch`
// statements when given a destination, avoiding an immediately-invoked `func() T { ... }()`.
func (e *emitter) isControlFlow(n *node) bool {
	n = plain(n)
	if n.kind == kConditional {
		return true
	}
	if n.kind == kCall {
		callee := n.kids[0]
		if callee.kind == kIdentifier && callee.text == "match" && e.env["match"] == nil {
			return true
		}
		if _, _, ok := chain(n); ok {
			return true
		}
	}
	return false
}

// simpleArg reports a tail-call argument that cannot trap or call user functions, so
// hoisting a subsequent control-flow argument ahead of it preserves evaluation order.
func simpleArg(n *node) bool {
	n = plain(n)
	switch n.kind {
	case kIdentifier, kNumber, kString, kTrue, kFalse:
		return true
	case kPropAccess:
		return simpleArg(n.kids[0])
	case kCall:
		// Pure constant-amount shifts and bitwise ops on simple operands cannot trap.
		if n.kids[0].kind == kPropAccess {
			m := strings.TrimPrefix(n.kids[0].kids[1].text, "__")
			switch m {
			case "and", "or", "xor", "not", "eq", "lt", "le", "gt", "ge", "addWrapping", "subWrapping", "mulWrapping":
				if !simpleArg(n.kids[0].kids[0]) {
					return false
				}
				for _, a := range callArgs(n) {
					if !simpleArg(a) {
						return false
					}
				}
				return true
			case "shiftLeft", "shiftRight":
				args := callArgs(n)
				return simpleArg(n.kids[0].kids[0]) && len(args) == 1 && plain(args[0]).kind == kNumber
			}
		}
	}
	return false
}

// tailCall assigns the new arguments and jumps back, so recursion runs in constant stack.
func (e *emitter) tailCall(n *node) {
	name := n.kids[0].text
	sig := e.env[name]
	var names, values []string
	args := callArgs(n)
	// Hoist control-flow tail arguments (e.g. `cond ? c + 1 : c` in hot bit loops) into
	// plain Go `if`/`switch` statements when all preceding arguments are side-effect-free,
	// eliminating immediately-invoked closures without altering trap order or `firstCopy`.
	allSimpleSoFar := true
	for i, a := range args {
		var code string
		var got *Type
		if e.opt.stmt && allSimpleSoFar && e.isControlFlow(a) && sig.Args[i].known() && !vague(sig.Args[i]) && sig.Args[i].K != tAny && sig.Args[i].K != tNever {
			tmp := e.temp()
			e.line("var %s %s", tmp, sig.Args[i])
			e.into(a, sig.Args[i], dest{assign: tmp})
			code, got = tmp, sig.Args[i]
		} else {
			code, got = e.expr(a, sig.Args[i])
		}
		allSimpleSoFar = allSimpleSoFar && simpleArg(a)
		if e.self.group != nil {
			names = append(names, e.self.group[name].params[i])
		} else if e.self.state != nil {
			names = append(names, e.self.state[i])
		} else {
			names = append(names, tcoParam(e.self.params[i], i))
		}
		values = append(values, e.coerce(code, got, sig.Args[i]))
	}
	e.self.used = true
	if e.self.group != nil {
		names, values = append(names, "state__s"), append(values, fmt.Sprint(e.self.group[name].state))
	}
	if len(names) > 0 { // a function of no arguments only jumps back
		e.line("%s = %s", strings.Join(names, ", "), strings.Join(values, ", "))
	}
	e.line("continue")
}

// local compiles one `const` inside a function body.
func (e *emitter) local(s *node) {
	d := s.child(kVarDeclList).child(kVarDecl)
	name, value := d.kids[0].text, d.kids[len(d.kids)-1]
	var want *Type
	if len(d.kids) == 3 {
		want = e.annotation(d.kids[1])
	}
	if pattern := d.kids[0]; patterned(pattern) {
		code, t := e.value(value, want)
		held := e.temp()
		e.line("%s := %s\n_ = %s", held, code, held)
		e.bind(pattern, held, t)
		return
	}
	if value.kind == kArrowFn && parts(value).result != nil {
		sig := e.signature(value)
		if generics := e.typeParams[sig]; len(generics) > 0 {
			sig = erased(sig, generics)
		}
		e.env[name] = sig
		e.line("var %s %s", ident(name), sig)
		args := sig.Args
		code, _ := e.lambda(value, args, sig.Ret)
		e.line("%s = %s\n_ = %s", ident(name), code, ident(name))
		return
	}
	// Lower `const x = cond ? a : b` and `const x = match(...)` directly into Go `if`/`switch`
	// statements writing to an unshadowable temp, avoiding immediately-invoked closures.
	if e.opt.stmt && e.isControlFlow(value) {
		t := e.choose(value, want)
		if t.known() && !vague(t) && t.K != tAny && t.K != tNever {
			tmp := e.temp()
			e.line("var %s %s", tmp, t)
			e.into(value, t, dest{assign: tmp})
			if want.known() {
				code, t := e.coerce(tmp, t, want), want
				e.line("var %s %s = %s\n_ = %s", ident(name), t, code, ident(name))
			} else {
				e.line("%s := %s\n_ = %s", ident(name), tmp, ident(name))
			}
			e.env[name] = t
			return
		}
	}
	code, t := e.expr(value, want)
	if want.known() {
		code, t = e.coerce(code, t, want), want
		e.line("var %s %s = %s\n_ = %s", ident(name), t, code, ident(name))
	} else {
		e.line("%s := %s\n_ = %s", ident(name), code, ident(name))
	}
	e.env[name] = t
}

// ---- match ----

// arm is one `tag: handler` entry of a `match`.
type arm struct {
	tag string
	fn  *node
}

// arms reads the handlers of a `match`.
func (e *emitter) arms(n *node) (out []arm) {
	for _, p := range n.kids {
		out = append(out, arm{p.kids[0].text, p.kids[len(p.kids)-1]})
	}
	return out
}

// variantsFor lists the cases of a scrutinee that is a union, or a union of unions.
func (e *emitter) variantsFor(value *node, t *Type) (map[string]*variant, []*Type, bool) {
	out := map[string]*variant{}
	var args []*Type
	add := func(u *union) {
		for _, v := range u.variants {
			out[v.tag] = v
		}
	}
	find := func(goName string) *union {
		for _, u := range e.reg.unions {
			if u.name == goName {
				return u
			}
		}
		return nil
	}
	if t.K == tUnion {
		add(find(t.Name))
		return out, t.Args, true
	}
	if t.K == tAny || t.K == tUnknown {
		// a union of unions, written out or under a name: every variant of each
		var every func(p *texpr) bool
		every = func(p *texpr) bool {
			if p.op == "union" {
				return !slices.ContainsFunc(p.args, func(each *texpr) bool { return !every(each) })
			}
			if m := e.reg.resolve(p, e.tparam); m.K == tUnion {
				add(find(m.Name))
				return true
			}
			source, named := e.reg.aliases[p.name]
			return named && every(parseType(source))
		}
		return out, args, every(parseType(e.typeString(e.typeOf(value).ID)))
	}
	return nil, nil, false
}

// substitute puts type arguments in place of a generic type's parameters.
func substitute(t *Type, params []string, args []*Type) *Type {
	if t.K == tParam {
		if i := slices.Index(params, t.Name); i >= 0 && i < len(args) {
			return args[i]
		}
		return t
	}
	if len(t.Args) == 0 && t.Ret == nil {
		return t
	}
	out := t.copied()
	for i, a := range out.Args {
		out.Args[i] = substitute(a, params, args)
	}
	if t.Ret != nil {
		out.Ret = substitute(t.Ret, params, args)
	}
	return out
}

// arm writes one case body, binding the arrow's parameter to found.
func (e *emitter) arm(a arm, found string, t *Type, want *Type, d dest) {
	if a.fn.kind != kArrowFn {
		e.fail(a.fn, "each arm is an arrow function")
		return
	}
	p := parts(a.fn)
	e.scope(func() {
		if len(p.params) > 0 {
			e.line("%s", e.bindParam(p.params[0], found, t))
		}
		e.into(p.body, want, d)
	})
}

// match compiles a `match` over a sum type into a Go type switch.
func (e *emitter) match(call *node, want *Type, d dest) {
	args := callArgs(call)
	if args[1].kind != kObjectLit {
		e.fail(args[1], "write the cases of a `match` here, as `{ name: ... }`: they cannot be a value made elsewhere")
		return
	}
	value, arms := args[0], e.arms(args[1])
	if !want.known() {
		want = e.choose(call, want)
	}
	scrutinee, t := e.expr(value, nil)
	byTag := map[string]arm{}
	for _, a := range arms {
		byTag[a.tag] = a
	}
	// `_` takes every case not written, and is given the whole value
	rest, wild := byTag["_"]
	for _, tag := range []string{"some", "none", "ok", "err"} {
		if _, written := byTag[tag]; !written && wild {
			byTag[tag] = rest
		}
	}
	switch t.K {
	case tOption:
		name := e.temp()
		e.line("if %s := %s; %s.Some {", name, scrutinee, name)
		e.arm(byTag["some"], name, t, want, d)
		e.line("} else {\n_ = %s", name)
		e.arm(byTag["none"], name, t, want, d)
		e.line("}")
		return
	case tResult:
		name := e.temp()
		e.line("if %s := %s; !%s.IsErr {", name, scrutinee, name)
		e.arm(byTag["ok"], name, t, want, d)
		e.line("} else {")
		e.arm(byTag["err"], name, t, want, d)
		e.line("}")
		return
	}
	if t.K == tUnion {
		if u := e.unionByName(t.Name); u != nil && u.nilLeaf {
			name := e.temp()
			e.line("if %s := %s; %s == nil {", name, scrutinee, name)
			if a, ok := byTag[u.emptyVar.tag]; ok {
				e.arm(a, name, &Type{K: tVariant, Name: u.emptyVar.goName, GoType: u.name}, want, d)
			} else if wild {
				e.arm(rest, name, t, want, d)
			} else {
				e.line("_ = %s\nrt.Unreachable()", name)
				if d.ret || (d.io != nil && d.assign == "") {
					e.line("panic(0)")
				}
			}
			e.line("} else {\n_ = %s", name)
			if a, ok := byTag[u.payloadVar.tag]; ok {
				e.arm(a, name, &Type{K: tVariant, Name: u.payloadVar.goName, GoType: u.name}, want, d)
			} else if wild {
				e.arm(rest, name, t, want, d)
			} else {
				e.line("rt.Unreachable()")
				if d.ret || (d.io != nil && d.assign == "") {
					e.line("panic(0)")
				}
			}
			e.line("}")
			return
		}
	}
	variants, targs, ok := e.variantsFor(value, t)
	if !ok {
		e.fail(value, "`match` needs a union with a `tag`, not `%s`", e.typeString(e.typeOf(value).ID))
		return
	}
	name := e.temp()
	subject := scrutinee
	if t.K == tAny {
		subject = "any(" + scrutinee + ")"
	}
	e.line("switch %s := %s.(type) {", name, subject)
	for _, a := range arms {
		if a.tag == "_" {
			continue
		}
		v := variants[a.tag]
		if v == nil {
			e.fail(a.fn, "no case `%s`", a.tag)
			continue
		}
		bound := &Type{K: tVariant, Name: v.goName, Args: targs}
		e.line("case %s:\n_ = %s", bound, name)
		e.arm(a, name, bound, want, d)
	}
	if wild {
		// C16.11: pass bound switch variable `name` (already has type `t` in default:)
		// instead of re-evaluating raw `scrutinee` AST!
		e.line("default:\n_ = %s", name)
		e.arm(rest, name, t, want, d)
	} else {
		e.line("default:\n_ = %s\nrt.Unreachable()", name)
		if d.ret || (d.io != nil && d.assign == "") {
			e.line("panic(0)")
		}
	}
	e.line("}")
}

// block wraps statements that compute a value into an expression.
func (e *emitter) block(t *Type, f func()) string {
	outer := e.self
	e.self = nil
	body := e.capture(f)
	e.self = outer
	return fmt.Sprintf("func() %s {\n%s}()", t, body)
}

// withContext is a parameter list with the context first.
func withContext(params []string) string {
	return strings.Join(append([]string{"ctx__ rt.Env"}, params...), ", ")
}

// isTop reports a name that means the top-level function here: a local may hide it.
func (e *emitter) isTop(name string) bool {
	return e.tops[name] != nil && e.env[name] == e.tops[name]
}

// steppedValue keeps the result of a `yield*` already written while the enclosing expression is built.
type steppedValue struct {
	code string
	t    *Type
}

// notes is what the last compilation has to say about optimisation, for `advise`.
var notes []string

// emit compiles a whole checked program to Go, returning the code or the errors.
func emit(p *program, opt options) (code string, errors []string) {
	var e *emitter
	// A refused expression has no type, and what reads it may stumble: what was already said
	// about the program is the answer then, not the stumble.
	defer func() {
		if crash := recover(); crash != nil {
			if e == nil || len(e.errors) == 0 {
				panic(crash)
			}
			code, errors = "", e.errors
		}
	}()
	e = &emitter{program: p, natives: library, reg: newRegistry(), opt: opt, env: map[string]*Type{}, tparam: map[string]*Type{}, monads: map[string]string{}, stateKinds: map[string]*stateMonadSpec{}, converters: map[string]string{}, typeParams: map[*Type][]string{}, globals: map[string]*Type{}, kindFns: map[string]kindFunction{}, computed: map[string]bool{}, values: map[string]bool{}, schemas: map[string]*derivedSchema{}, judged: map[*node]bool{}, at: p.tree.root}
	e.reg.natives = library
	e.names = programNames(p.tree.root)
	if opt.loops {
		e.joinSteps(p.tree.root)
	}
	e.stepped = map[*node]steppedValue{}
	e.tops = map[string]*Type{}
	e.directIO = map[string]bool{}
	e.comparers, e.showers = map[string]bool{}, map[string]bool{}
	e.data.needs = map[string]string{}
	e.out = &strings.Builder{}
	var values []*node
	for _, s := range p.tree.root.kids {
		if s.kind == kVarStmt {
			d := s.child(kVarDeclList).child(kVarDecl)
			if d.kids[0].kind != kIdentifier {
				e.fail(d, "take fields apart inside a function, not at the top level")
				return "", e.errors
			}
			e.values[d.kids[0].text] = true
		}
	}
	for _, s := range p.tree.root.kids {
		switch s.kind {
		case kTypeAlias:
			e.declareType(s)
		case kInterface:
			if name, out, ok := readKind(e.sourceOf(s)); ok {
				e.reg.kinds[name] = out
			}
		}
	}
	for _, s := range p.tree.root.kids {
		switch s.kind {
		case kTypeAlias:
			e.fillType(s)
		case kVarStmt:
			values = append(values, s.child(kVarDeclList).child(kVarDecl))
		case kEndOfFile, kInterface:
		case kImportDecl: // of a library: its names are written as they are used
		default:
			e.fail(s, "not allowed at the top level")
		}
	}
	e.reg.boxRecords()
	// OPT-C8: specialize eligible 2-variant recursive ADTs (one 0-field empty/leaf variant +
	// one payload variant) to `*U__node` where nil = empty leaf.
	if opt.stmt {
		e.specializeNilLeafUnions()
	}
	// C16.3: topologically order top-level constants using the whole-program `astIndex` DAG
	// so `newtype` declarations run as early as their dependencies allow without jumping
	// ahead of constants (like `regex(...)`) that their validator predicates reference!
	values = p.ensureIndex().orderTopDecls(values)
	// Function signatures first: they may call each other in any order.
	circles := e.circles(values)
	for _, d := range values {
		if word, kind, ok := e.dictionaryOf(d); ok {
			e.declareDictionary(d, word, kind)
			continue
		}
		if v := d.kids[len(d.kids)-1]; v.kind == kArrowFn {
			if kinds := e.kindParams(v); len(kinds) > 0 {
				e.kindFns[d.kids[0].text] = kindFunction{v, kinds}
				continue
			}
			sig := e.signature(v)
			// one of a circle that grows is held over `any`, and so are all who call round it
			if generics := e.typeParams[sig]; len(generics) > 0 && circles[d.kids[0].text] {
				sig = erased(sig, generics)
			}
			e.env[d.kids[0].text] = sig
			e.tops[d.kids[0].text] = sig
		}
	}
	// Precompute mutual TCO groups and eligible direct-style IO workers (`OPT-C1`) before
	// emitting constants/main or function bodies so EVERY call site (including `main`) can
	// target `f__run` directly.
	var plain []*node
	for _, d := range values {
		if v := d.kids[len(d.kids)-1]; v.kind == kArrowFn && len(e.kindParams(v)) == 0 {
			plain = append(plain, d)
		}
	}
	grouped := map[*node]bool{}
	groups := e.tailGroups(plain)
	for _, g := range groups {
		for _, d := range g {
			grouped[d] = true
		}
	}
	if opt.fuse {
		for _, d := range plain {
			if grouped[d] {
				continue
			}
			name := d.kids[0].text
			sig := e.env[name]
			if sig != nil && sig.K == tFunc && len(e.typeParams[sig]) == 0 && sig.Ret != nil && sig.Ret.K == tIO {
				elem := sig.Ret.elem()
				if elem.known() && !vague(elem) && elem.K != tNever {
					e.directIO[name] = true
				}
			}
		}
	}
	// Then constants, in order; then the function bodies, which may use them.
	mainCode := ""
	// the tests the file exports, in the order written: what `main` runs when they are asked for
	var tests []string
	// Constants are computed inside main, in order, so that the trap handler and the
	// profilers see the work. Package initialisation would hide it from both.
	setup := &strings.Builder{}
	for _, d := range values {
		name, value := d.kids[0].text, d.kids[len(d.kids)-1]
		if _, _, ok := e.dictionaryOf(d); ok || value.kind == kArrowFn {
			continue
		}
		var want *Type
		if len(d.kids) == 3 && name != "main" {
			want = e.annotation(d.kids[1])
		}
		// C16.4: guard len(d.kids) == 3 so unannotated `export const main = ...` does not
		// pass the RHS expression to e.annotation()!
		if name == "main" && len(d.kids) == 3 && e.checked(value).K == tIO {
			want = e.annotation(d.kids[1])
		}
		var code string
		var t *Type
		pre := e.capture(func() {
			code, t = e.expr(value, want)
			if want.known() {
				code, t = e.coerce(code, t, want), want
			}
		})
		// a test is run where the named file exports it by itself: one of an imported file is
		// that file's to run, and one inside another value would be passed over in silence.
		// C19: match exact opaque `TestCase` type rather than substring `"TestCase"` (so user
		// `type MyTestCase = ...` is never misidentified).
		if hasOpaque(t, "TestCase") && d.parent.parent.child(kExport) != nil && !imported.MatchString(name) {
			if t.K == tOpaque && t.Name == "TestCase" {
				tests = append(tests, ident(name))
			} else {
				e.errors = append(e.errors, fmt.Sprintf("%s error: `%s` holds tests and they would not be run: export each test under a name of its own", e.where(d.pos), name))
			}
		}
		if name == "main" {
			if t.K != tIO { // a `main` that is a value prints it
				if saysItself(t) {
					code += ".Show()"
				}
				code = "rt.Print(" + code + ")"
			}
			mainCode = pre + "return (" + code + ")(ctx__)"
			continue
		}
		e.env[name] = t
		fmt.Fprintf(&e.decls, "var %s %s\n\n", ident(name), t)
		fmt.Fprintf(setup, "%s%s = %s\n", pre, ident(name), code)
	}
	for _, g := range groups {
		e.group(g)
	}
	for _, d := range values {
		if v := d.kids[len(d.kids)-1]; v.kind == kArrowFn && len(e.kindParams(v)) == 0 && !grouped[d] {
			e.function(d.kids[0].text, v)
		}
	}
	for _, d := range values {
		if word, kind, ok := e.dictionaryOf(d); ok {
			e.writeDictionary(d, word, kind)
		}
	}
	for i := 0; i < len(e.queue); i++ { // specialising may ask for more
		s := e.queue[i]
		e.kindBound = s.bound
		e.env[s.name] = e.globals[s.name]
		e.function(s.name, e.kindFns[s.of].fn)
		e.kindBound = nil
	}
	e.checkData()
	e.checkLiterals(p.tree.root)
	// `test` runs the tests in place of `main`; a file of tests alone runs them however it is run
	if len(tests) > 0 && (opt.test || mainCode == "") {
		mainCode = "return rt.RunTests(" + strings.Join(tests, ", ") + ")(ctx__)"
	}
	if opt.test && len(tests) == 0 {
		e.errors = append(e.errors, "error: no tests here: `export const adds = test(\"adds\", () => expect(add(1, 2), 3));` with `import { test, expect } from \"std/testing\"`")
	}
	if mainCode == "" {
		e.errors = append(e.errors, "error: a program needs `export const main: Main = ...`")
		mainCode = "return rt.Unit{}, nil"
	}
	// Derived schema initializers run first inside `main()` (inside `rt.Run`'s trap handler
	// and profiler) rather than in a Go `func init()`, guaranteeing zero `func init()`
	// declarations ever exist in generated code (OPT-S5).
	notes = append(notes, e.notes...)
	written := "// Code generated by the compiler. DO NOT EDIT.\npackage main\n\nimport \"lang/rt\"\n\n" +
		"// Every function is given the context it runs in. Outside all of them there is none.\nvar ctx__ rt.Env\n\n" +
		e.typeDecls() + e.decls.String() +
		"func main() {\nrt.Run(rt.IO[rt.Unit](func(ctx__ rt.Env) (rt.Unit, any) {\n" + e.inits.String() + setup.String() + mainCode + "\n}))\n}\n"
	if len(e.reg.boxed) > 0 {
		written = addressed(written, e.reg.boxed)
	}
	if len(e.errors) == 0 {
		p.facts = e.describe()
	}
	return written, e.errors
}

// tailCalls reports a call of name in return position.
func tailCalls(n *node, name string) bool {
	switch n.kind {
	case kParen:
		return tailCalls(n.kids[0], name)
	case kConditional:
		return tailCalls(n.kids[2], name) || tailCalls(n.kids[4], name)
	case kBlock:
		for _, s := range n.kids {
			if s.kind == kReturn && tailCalls(s.kids[0], name) {
				return true
			}
		}
	case kCall:
		if _, arms, ok := chain(n); ok {
			return slices.ContainsFunc(arms, func(a choiceArm) bool {
				return a.fn.kind == kArrowFn && tailCalls(parts(a.fn).body, name)
			})
		}
		callee := n.kids[0]
		if callee.kind != kIdentifier {
			return false
		}
		if callee.text == name {
			return true
		}
		if _, ok := failing(callee); ok { // `return yield* f(x)` gives back what `f(x)` gives
			statements := doStatements(n)
			last := yielded(statements[len(statements)-1])
			return last != nil && tailCalls(last, name)
		}
		if callee.text == "match" {
			for _, arm := range callArgs(n)[1].kids {
				fn := arm.kids[len(arm.kids)-1]
				if fn.kind == kArrowFn && tailCalls(fn.kids[len(fn.kids)-1], name) {
					return true
				}
			}
		}
	}
	return false
}

// hasOpaque reports whether t is or directly contains the built-in opaque type `name` (`C19`).
func hasOpaque(t *Type, name string) bool {
	if t == nil {
		return false
	}
	if t.K == tOpaque && t.Name == name {
		return true
	}
	return slices.ContainsFunc(t.Args, func(a *Type) bool { return hasOpaque(a, name) }) || hasOpaque(t.Ret, name)
}

// vague reports a type that fell back to `any` somewhere inside.
func vague(t *Type) bool {
	return t != nil && (t.K == tAny || t.K == tUnknown || slices.ContainsFunc(t.Args, vague) || vague(t.Ret))
}

// sunk finds, in a block that ends in `return c ? a : b`, the definitions only one branch
// reads: those are worked out in that branch, as a lazy language would. A value the other
// branch hands on is then not held back by a computation it never wanted, and may be updated
// where it is. choice is nil when there is nothing to move.
func sunk(statements []*node) (keep, then, other []*node, choice *node) {
	if len(statements) == 0 { // C20: guard empty block
		return nil, nil, nil, nil
	}
	last := statements[len(statements)-1]
	if last.kind != kReturn || len(last.kids) != 1 || unparen(last.kids[0]).kind != kConditional {
		return nil, nil, nil, nil
	}
	c := unparen(last.kids[0])
	reads := func(name string, in []*node) bool {
		return slices.ContainsFunc(in, func(n *node) bool { return slices.Contains(identifiers(n), name) })
	}
	for i := len(statements) - 2; i >= 0; i-- {
		s := statements[i]
		if s.kind != kVarStmt {
			return nil, nil, nil, nil
		}
		pattern := s.child(kVarDeclList).child(kVarDecl).kids[0]
		inThen := pattern.kind == kIdentifier && (reads(pattern.text, then) || reads(pattern.text, []*node{c.kids[2]}))
		inOther := pattern.kind == kIdentifier && (reads(pattern.text, other) || reads(pattern.text, []*node{c.kids[4]}))
		// never past a later step that uses what this one reads: that step may be an update,
		// which could then not be done in place. (Sinking a definition read by only one branch
		// of `?:` is intentional language semantics at every optimization level; see 212_branch_definitions.ts.)
		value := s.child(kVarDeclList).child(kVarDecl)
		crosses := slices.ContainsFunc(identifiers(value.kids[len(value.kids)-1]), func(name string) bool { return reads(name, keep) })
		switch {
		case crosses || inThen == inOther || reads(pattern.text, keep) || reads(pattern.text, []*node{c.kids[0]}):
			keep = append([]*node{s}, keep...)
		case inThen:
			then = append([]*node{s}, then...)
		default:
			other = append([]*node{s}, other...)
		}
	}
	if len(then)+len(other) == 0 {
		return nil, nil, nil, nil
	}
	return keep, then, other, c
}

// branches writes a block whose definitions were moved into the branches that read them.
func (e *emitter) branches(keep, then, other []*node, choice *node, want *Type, d dest) {
	for _, s := range keep {
		e.local(s)
	}
	cond, _ := e.expr(choice.kids[0], simple(tBool))
	e.line("if %s {", cond)
	for i, side := range [][]*node{then, other} {
		if i == 1 {
			e.line("} else {")
		}
		e.scope(func() {
			for _, s := range side {
				e.local(s)
			}
			e.into(choice.kids[2+2*i], want, d)
		})
	}
	e.line("}")
}

// literal matches a constant written in the Go: a number, a text or a truth value.
var literal = regexp.MustCompile(`^(rt\.(Int|Byte|[IU]\d+)\(-?\d+\)|float64\(-?[\d.]+(e[-+]?\d+)?\)|"(\\.|[^"\\])*"|true|false)$`)

// once declares a package variable for a value that never changes and reads nothing local, so
// that it is built one time and not each time the line it stands on runs: a list written out, a
// derived order, a row schema. Generic code, and what `init` must build first, stay in place.
func (e *emitter) once(code string) string {
	if len(e.tparam) > 0 || strings.Contains(code, "ctx__") || strings.Contains(code, "__d") {
		return code
	}
	return e.declare(code, func(name string) string { return "var " + name + " = " + code })
}

// declare writes a package-level declaration the first time its code is asked for.
func (e *emitter) declare(key string, write func(name string) string) string {
	if name, ok := e.built[key]; ok {
		return name
	}
	if e.built == nil {
		e.built = map[string]string{}
	}
	name := fmt.Sprintf("once__%d", len(e.built)+1)
	e.built[key] = name
	fmt.Fprintf(&e.decls, "%s\n\n", write(name))
	return name
}

// erased is a generic signature with its parameters held as `any`.
func erased(sig *Type, generics []string) *Type {
	anys := make([]*Type, len(generics))
	for i := range anys {
		anys[i] = simple(tAny)
	}
	out := &Type{K: tFunc, Ret: substitute(sig.Ret, generics, anys)}
	for _, a := range sig.Args {
		out.Args = append(out.Args, substitute(a, generics, anys))
	}
	return out
}

// growsType reports a type whose body names it with something other than its own parameters.
func growsType(name, body string, params []string) bool {
	words := lex(body)
	for i, w := range words {
		if w != name || i+1 >= len(words) || words[i+1] != "<" {
			continue
		}
		var given []string
		for depth, j := 0, i+1; j < len(words); j++ {
			switch words[j] {
			case "<", "{", "(", "[":
				depth++
			case ">", "}", ")", "]":
				depth--
			}
			if depth == 0 {
				break
			}
			if j > i+1 {
				given = append(given, words[j])
			}
		}
		if strings.Join(given, "") != strings.Join(params, ",") {
			return true
		}
	}
	return false
}

// circles names the functions that, through themselves or each other, are called again at a
// type built around the one they were called at.
func (e *emitter) circles(values []*node) map[string]bool {
	functions := map[string]*node{}
	for _, d := range values {
		if v := d.kids[len(d.kids)-1]; v.kind == kArrowFn && len(parts(v).typeParams) > 0 {
			functions[d.kids[0].text] = v
		}
	}
	calls := map[string]map[string]bool{}
	for name, fn := range functions {
		calls[name] = map[string]bool{}
		var walk func(n *node)
		walk = func(n *node) {
			if n.kind == kCall && n.kids[0].kind == kIdentifier && functions[n.kids[0].text] != nil {
				calls[name][n.kids[0].text] = true
			}
			for _, k := range n.kids {
				walk(k)
			}
		}
		walk(parts(fn).body)
	}
	reaches := func(from, to string) bool {
		seen := map[string]bool{}
		var walk func(at string) bool
		walk = func(at string) bool {
			for next := range calls[at] {
				if next == to {
					return true
				}
				if !seen[next] {
					seen[next] = true
					if walk(next) {
						return true
					}
				}
			}
			return false
		}
		return walk(from)
	}
	out := map[string]bool{}
	for name, fn := range functions {
		for other := range calls[name] {
			if other != name && !reaches(other, name) {
				continue // a call that does not come back cannot go on for ever
			}
			if !e.grows(other, fn, parts(fn).typeParams) {
				continue
			}
			for each := range functions {
				if each == name || reaches(name, each) && reaches(each, name) {
					out[each] = true
				}
			}
		}
	}
	return out
}

// grows reports a function that calls itself at a type built around its own, as `depth<List<T>>`
// inside `depth<T>`: each call would be another Go function, for ever.
func (e *emitter) grows(name string, fn *node, generics []string) bool {
	// within is how deeply in brackets a parameter first stands in a written type, or -1
	within := func(written, param string) int {
		depth := 0
		words := lex(written)
		for _, w := range words {
			switch w {
			case "<", "{", "(", "[":
				depth++
			case ">", "}", ")", "]":
				depth--
			case param:
				return depth
			}
		}
		return -1
	}
	a := parts(fn)
	var walk func(n *node) bool
	walk = func(n *node) bool {
		if n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == name {
			for _, given := range typeArgs(n) {
				if slices.ContainsFunc(generics, func(p string) bool { return within(e.sourceOf(given), p) > 0 }) {
					return true
				}
			}
			for i, arg := range callArgs(n) {
				if i >= len(a.params) || len(a.params[i].kids) < 2 {
					continue
				}
				declared, passed := e.sourceOf(a.params[i].kids[len(a.params[i].kids)-1]), e.printed(e.typeOf(arg).ID)
				if slices.ContainsFunc(generics, func(p string) bool { return within(passed, p) > within(declared, p) && within(declared, p) >= 0 }) {
					return true
				}
			}
		}
		return slices.ContainsFunc(n.kids, walk)
	}
	return walk(a.body)
}

// discriminant is the field whose literal text differs between every case of a union: `tag`
// where it serves, and else the first that does.
func discriminant(members []*node) string {
	// texts gives the fields of a case that are written as a literal text
	texts := func(m *node) (names []string, values map[string]string) {
		values = map[string]string{}
		if m.kind != kTypeLiteral {
			return nil, values
		}
		for _, p := range m.kids {
			parts := p.kids
			for len(parts) > 0 && parts[0].kind == kReadonlyKw {
				parts = parts[1:]
			}
			if len(parts) == 2 && parts[1].kind == kLiteralType && len(parts[1].kids) > 0 {
				if text, _, ok := constantText(parts[1].kids[0]); ok {
					names, values[parts[0].text] = append(names, parts[0].text), text
				}
			}
		}
		return names, values
	}
	names, _ := texts(members[0])
	if slices.Contains(names, "tag") || len(members) < 2 {
		return "tag"
	}
	for _, name := range names {
		seen := map[string]bool{}
		if !slices.ContainsFunc(members, func(m *node) bool {
			_, values := texts(m)
			v, ok := values[name]
			if !ok || seen[v] {
				return true
			}
			seen[v] = true
			return false
		}) {
			return name
		}
	}
	return "tag"
}
