// The compiler's view of types, built from the checker's printed types and from annotations.
package main

import (
	"fmt"
	"hash/crc32"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// kind is which of the language's types a value has.
type kind int

const (
	tUnknown kind = iota
	tNever
	tAny
	tUnit
	tBool
	tFloat
	tString
	tInt // name: Int, I32, U8 ...
	tOption
	tResult
	tList
	tDict
	tIO
	tSTM
	tFiber
	tChannel
	tRef
	tSchema
	tRefinement
	tOrd
	tEq
	tShow
	tDerived
	tFunc
	tUnion   // name of a registered union
	tVariant // name of one struct in a union
	tRecord  // name of a registered record
	tParam   // a type parameter
	tOpaque  // a run-time type with no parameters: rt.<name>
	tKind    // a type-level function: Option or List
	tSecret
	tRegex
	tGrammar
	tNewtype
	tService
	tStream
)

// Type is the emitter's view of a type: enough to choose the Go type and the operations.
type Type struct {
	K      kind
	Name   string
	GoType string // optional explicit Go spelling (used for nil-leaf pointer ADT variants, `OPT-C8`)
	Args   []*Type
	Ret    *Type
	// Range is "lo..hi" for an integer known to be between them
	Range string
	// Enum lists the values, quoted, of a string known to be one of some literals
	Enum []string
	// Checked names the check a value of a `Refined` type has passed. It changes nothing in
	// how the value is held, only how it may be read from outside data.
	Checked string
	// Mark is what a marked type promises beyond its Go form: "nonzero", "natural", "positive"
	// or "nonempty". It too changes only how the value may be read from outside data.
	Mark string
	// Alts are the members of a union of unlike values, held as `any`
	Alts []*Type
	// Fails is a `Result`'s error where it was written: Go holds it untyped, and a pattern that
	// looks inside it has to know what to ask for
	Fails *Type
}

// simple is a type with no parts.
func simple(k kind) *Type { return &Type{K: k} }

// of is a type built from others, such as a list of strings.
func of(k kind, args ...*Type) *Type { return &Type{K: k, Args: args} }

// named is a record, sum type or type parameter.
func named(k kind, name string) *Type { return &Type{K: k, Name: name} }

// copied is the same type with a list of arguments of its own, keeping what it promises.
func (t *Type) copied() *Type {
	out := *t
	out.Args = slices.Clone(t.Args)
	return &out
}

// elem is what a container holds.
func (t *Type) elem() *Type {
	if t == nil || len(t.Args) == 0 {
		return simple(tUnknown)
	}
	return t.Args[0]
}

// known reports whether the type can be written down in Go.
func (t *Type) known() bool {
	if t == nil || t.K == tUnknown || t.K == tNever {
		return false
	}
	for _, a := range t.Args {
		if !a.known() {
			return false
		}
	}
	return t.Ret == nil || t.Ret.K != tUnknown
}

var wrappers = map[kind]string{tOption: "rt.Option", tResult: "rt.Result", tList: "rt.List", tDict: "rt.Dict", tIO: "rt.IO",
	tSTM: "rt.STM", tChannel: "rt.Channel", tRef: "rt.Ref", tSchema: "rt.Schema", tRefinement: "rt.Refinement",
	tOrd: "rt.Ord", tEq: "rt.Eq", tShow: "rt.Show", tDerived: "rt.Derived", tSecret: "rt.Secret", tRegex: "rt.Regex", tGrammar: "rt.Grammar", tNewtype: "rt.Newtype", tService: "rt.Service", tStream: "rt.Stream"}

// String is the Go spelling.
func (t *Type) String() string {
	if t == nil {
		return "any"
	}
	args := func() string {
		parts := make([]string, len(t.Args))
		for i, a := range t.Args {
			parts[i] = a.String()
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	switch t.K {
	case tAny, tUnknown:
		return "any"
	case tNever, tUnit:
		return "rt.Unit"
	case tBool:
		return "bool"
	case tFloat:
		return "float64"
	case tString:
		return "string"
	case tInt:
		return "rt." + t.Name
	case tOpaque:
		return "rt." + t.Name
	case tFiber:
		return "*rt.Fiber" + args()
	case tFunc:
		parts := make([]string, len(t.Args))
		for i, a := range t.Args {
			parts[i] = a.String()
		}
		return "func(" + strings.Join(parts, ", ") + ") " + t.Ret.String()
	case tUnion, tVariant, tRecord, tParam:
		if t.GoType != "" {
			return t.GoType
		}
		if len(t.Args) > 0 {
			return t.Name + args()
		}
		return t.Name
	}
	return wrappers[t.K] + args()
}

// same compares types by their written form.
func same(a, b *Type) bool { return a.String() == b.String() }

// identity is String with the ranges: two shapes differ when a schema of them would.
func (t *Type) identity() string {
	if t == nil {
		return ""
	}
	var out strings.Builder
	out.WriteString(t.String() + t.Range + t.Checked + t.Mark + strings.Join(t.Enum, "|"))
	for _, a := range t.Args {
		out.WriteString("," + a.identity())
	}
	alts := make([]string, len(t.Alts))
	for i, a := range t.Alts {
		alts[i] = a.identity()
	}
	slices.Sort(alts)
	for _, a := range slices.Compact(alts) {
		out.WriteString("|" + a)
	}
	return out.String() + t.Ret.identity()
}

// ---- declarations ----

// field is one field of a record or variant.
type field struct {
	ts  string // name in the source
	typ *Type
}

// variant is one tagged case of a sum type.
type variant struct {
	tag    string
	goName string
	fields []field
}

// union is a sum type and its cases.
type union struct {
	name        string
	params      []string
	loose       []string // parameters of a type that grows: held as `any`
	variants    []*variant
	builtin     bool
	by          string   // the field that tells its cases apart, where that is not `tag`
	told        string   // "bool" where that field is a boolean rather than text
	nilLeaf     bool     // OPT-C8: 2-variant recursive ADT specialized to `*payloadVar.goName` (empty = nil)
	emptyVar    *variant // 0-field variant represented by nil
	payloadVar  *variant // payload variant represented by `*payloadVar.goName`
	emptyRank   int
	payloadRank int
}

// disc is the field whose value says which case a value of the union is.
func (u *union) disc() string {
	if u.by != "" {
		return u.by
	}
	return "tag"
}

// record is a declared or anonymous object type.
type record struct {
	name   string
	params []string
	loose  []string // parameters of a type that grows: held as `any`
	fields []field
	alias  bool // declared by the program
}

// registry holds every type of the program, so equal shapes share one Go declaration.
type registry struct {
	natives natives
	kinds   map[string]string // the program's kinds: the type each gives, `__arg` for its argument
	unions  map[string]*union
	records map[string]*record
	aliases map[string]string // other aliases: name -> source of the type
	generic map[string]alias  // and those with parameters
	own     map[string]bool   // type names the program declared: they win over the library's
	order   []string          // generated declarations, in order
	boxed   map[string]bool   // records that hold themselves, and so are pointers
	opening map[string]bool   // aliases being written out, so that one that holds itself ends
	written bool              // the type being resolved is one the program wrote, not the checker's
}

// asWritten resolves what the program wrote, from here until the function it gives is called.
func (r *registry) asWritten() func() {
	before := r.written
	r.written = true
	return func() { r.written = before }
}

// newRegistry starts with the built-in sum types, `Option` and `Result`.
func newRegistry() *registry {
	r := &registry{generic: map[string]alias{}, kinds: map[string]string{}, unions: map[string]*union{}, records: map[string]*record{}, aliases: map[string]string{}, own: map[string]bool{}, boxed: map[string]bool{}, opening: map[string]bool{}}
	builtin := func(name string, variants ...*variant) {
		r.unions[name] = &union{name: "rt." + name, variants: variants, builtin: true}
	}
	v := func(tag, goName string, fields ...field) *variant { return &variant{tag, "rt." + goName, fields} }
	str := func(n string) field { return field{n, simple(tString)} }
	builtin("Ordering", v("less", "Less"), v("equal", "Equal"), v("greater", "Greater"))
	builtin("FileError", v("notFound", "NotFound"), v("denied", "Denied"), v("io", "IOFailed", str("reason")))
	builtin("NetError", v("unreachable", "Unreachable_"), v("timeout", "Timeout"), v("status", "Status", field{"code", named(tInt, "Int")}))
	builtin("DecodeError", v("syntax", "SyntaxError"), v("missing", "Missing", str("field")), v("unexpected", "Unexpected", str("field")),
		v("duplicate", "Duplicate", str("field")), v("wrongType", "WrongType", str("field")), v("invalid", "Invalid", str("field")), v("tooLarge", "TooLarge"))
	builtin("DbError", v("database", "DbFailed", str("reason")))
	builtin("Closed", v("closed", "Closed"))
	builtin("SocketError", v("refused", "SocketRefused"), v("closed", "SocketClosed"), v("timedOut", "SocketTimedOut"),
		v("tooLong", "SocketTooLong"), v("failed", "SocketFailed", str("reason")))
	builtin("ListView", v("nil", "Nil"), v("cons", "Cons", field{"head", named(tParam, "T")}, field{"tail", of(tList, named(tParam, "T"))}))
	r.unions["ListView"].params = []string{"T"}
	r.records["rt.Request"] = &record{name: "rt.Request", fields: []field{str("method"), str("path"), {"body", named(tOpaque, "Untrusted")}}}
	num := func(n string) field { return field{n, named(tInt, "Int")} }
	r.records["rt.Lexeme"] = &record{name: "rt.Lexeme", fields: []field{str("kind"), str("text"), num("at"), num("line"), num("column")}}
	r.records["rt.ParseError"] = &record{name: "rt.ParseError", fields: []field{num("line"), num("column"), {"expected", of(tList, simple(tString))}, str("found")}}
	r.records["rt.Response"] = &record{name: "rt.Response", fields: []field{{"status", named(tInt, "Int")}, str("body")}}
	return r
}

// record returns the struct for a set of fields; equal shapes share one struct.
func (r *registry) record(fields []field, params []string) *Type {
	if params == nil { // a shape that mentions type parameters is a generic struct
		var find func(t *Type)
		find = func(t *Type) {
			if t == nil {
				return
			}
			if t.K == tParam && !slices.Contains(params, t.Name) {
				params = append(params, t.Name)
			}
			for _, a := range t.Args {
				find(a)
			}
			find(t.Ret)
		}
		for _, f := range fields {
			find(f.typ)
		}
	}
	of := func(name string, params []string) *Type {
		out := named(tRecord, name)
		for _, p := range params {
			out.Args = append(out.Args, named(tParam, p))
		}
		return out
	}
	sorted := slices.Clone(fields)
	slices.SortFunc(sorted, func(a, b field) int { return strings.Compare(a.ts, b.ts) })
	// The checker's own account of a value may know more than the program wrote, as that a list
	// is not empty: it is still the record written, so where no record is the same to the mark,
	// one that differs only in marks will do, and a record made here carries none. A written
	// type says what it means, and a schema is made from it: it matches only exactly.
	loose, looseArgs := "", []string(nil)
	for _, name := range r.order {
		rec := r.records[name]
		if rec == nil || len(rec.fields) != len(sorted) || len(rec.params) != len(params) {
			continue
		}
		exact, near := true, true
		have := slices.Clone(rec.fields)
		slices.SortFunc(have, func(a, b field) int { return strings.Compare(a.ts, b.ts) })
		// a parameter is the one it is by where it first stands, not by what it is called
		theirs, mine := used(have), used(sorted)
		if !slices.Equal(rec.params, params) {
			if len(theirs) != len(mine) || len(mine) != len(params) {
				continue
			}
			as := make([]*Type, len(mine))
			for i, p := range mine {
				as[i] = named(tParam, p)
			}
			for i := range have {
				have[i].typ = substitute(have[i].typ, theirs, as)
			}
		}
		for i := range have {
			named := have[i].ts == sorted[i].ts
			exact = exact && named && have[i].typ.identity() == sorted[i].typ.identity()
			near = near && named && unmarked(have[i].typ).identity() == unmarked(sorted[i].typ).identity()
		}
		if !exact && !near {
			continue
		}
		// the arguments in the order that record takes them
		args := params
		if !slices.Equal(rec.params, params) {
			args = make([]string, len(rec.params))
			for i, p := range rec.params {
				args[i] = mine[slices.Index(theirs, p)]
			}
		}
		if exact {
			return of(name, args)
		}
		if loose == "" {
			loose, looseArgs = name, args
		}
	}
	if !r.written {
		if loose != "" {
			return of(loose, looseArgs)
		}
		fields = slices.Clone(fields)
		for i := range fields {
			fields[i].typ = unmarked(fields[i].typ)
		}
	}
	name := fmt.Sprintf("record%d", len(r.records))
	r.records[name] = &record{name: name, fields: fields, params: params}
	r.order = append(r.order, name)
	return of(name, params)
}

// used lists the type parameters fields mention, in the order they first do.
func used(fields []field) (out []string) {
	var find func(t *Type)
	find = func(t *Type) {
		if t == nil {
			return
		}
		if t.K == tParam && !slices.Contains(out, t.Name) {
			out = append(out, t.Name)
		}
		for _, a := range t.Args {
			find(a)
		}
		find(t.Ret)
	}
	for _, f := range fields {
		find(f.typ)
	}
	return out
}

// ---- parsing type text ----

// texpr is a parsed type as the checker prints it.
type texpr struct {
	op      string // name, func, object, union, inter, literal, tuple, array
	name    string
	args    []*texpr
	members []tmember
	params  []string
	ret     *texpr
}

// tmember is one field of an object type.
type tmember struct {
	name string
	typ  *texpr
}

// tparser reads printed types back into structure.
type tparser struct {
	toks []string
	i    int
}

// lex splits a type's text into tokens.
func lex(s string) (toks []string) {
	r := []rune(s)
	for i := 0; i < len(r); {
		c := r[i]
		switch {
		case unicode.IsSpace(c):
			i++
		case c == '"' || c == '\'' || c == '`':
			j := i + 1
			for j < len(r) && r[j] != c {
				if r[j] == '\\' {
					j++
				}
				j++
			}
			toks = append(toks, string(r[i:min(j+1, len(r))]))
			i = j + 1
		case unicode.IsLetter(c) || c == '_' || c == '$' || unicode.IsDigit(c) || c == '-':
			j := i + 1
			for j < len(r) && (unicode.IsLetter(r[j]) || unicode.IsDigit(r[j]) || r[j] == '_' || r[j] == '$' || r[j] == '.' && c != '-') {
				j++
			}
			toks = append(toks, string(r[i:j]))
			i = j
		case c == '=' && i+1 < len(r) && r[i+1] == '>':
			toks = append(toks, "=>")
			i += 2
		case c == '.' && i+2 < len(r) && r[i+1] == '.' && r[i+2] == '.':
			toks = append(toks, "...")
			i += 3
		default:
			toks = append(toks, string(c))
			i++
		}
	}
	return toks
}

// peek is the next token without taking it.
func (p *tparser) peek() string {
	if p.i < len(p.toks) {
		return p.toks[p.i]
	}
	return ""
}

// next takes one token.
func (p *tparser) next() string { t := p.peek(); p.i++; return t }

// eat takes the token only if it is the one expected.
func (p *tparser) eat(t string) bool {
	if p.peek() == t {
		p.i++
		return true
	}
	return false
}

// union parses `A | B`.
func (p *tparser) union() *texpr {
	p.eat("|")
	parts := []*texpr{p.inter()}
	for p.eat("|") {
		parts = append(parts, p.inter())
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return &texpr{op: "union", args: parts}
}

// inter parses `A & B`, which the language uses for refinements and units.
func (p *tparser) inter() *texpr {
	parts := []*texpr{p.postfix()}
	for p.eat("&") {
		parts = append(parts, p.postfix())
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return &texpr{op: "inter", args: parts}
}

// postfix parses array suffixes.
func (p *tparser) postfix() *texpr {
	p.eat("readonly")
	t := p.primary()
	for p.eat("[") {
		if p.peek() != "]" {
			index := p.union()
			p.eat("]")
			t = &texpr{op: "index", args: []*texpr{t, index}}
			continue
		}
		p.eat("]")
		t = &texpr{op: "array", args: []*texpr{t}}
	}
	return t
}

// function parses `(a: T, b: U) => R` after the opening parenthesis.
func (p *tparser) function(typeParams []string) *texpr {
	f := &texpr{op: "func", params: typeParams}
	for p.peek() != ")" && p.peek() != "" {
		p.eat("...")
		p.next() // parameter name
		p.eat("?")
		p.eat(":")
		f.args = append(f.args, p.union())
		p.eat(",")
	}
	p.eat(")")
	p.eat("=>")
	f.ret = p.union()
	return f
}

// primary parses one type atom.
func (p *tparser) primary() *texpr {
	switch t := p.next(); t {
	case "<":
		var params []string
		for p.peek() != ">" && p.peek() != "" {
			params = append(params, p.next())
			for p.peek() != "," && p.peek() != ">" && p.peek() != "" {
				p.next() // constraint
			}
			p.eat(",")
		}
		p.eat(">")
		p.eat("(")
		return p.function(params)
	case "(":
		if p.peek() == ")" || p.i+1 < len(p.toks) && p.toks[p.i+1] == ":" {
			return p.function(nil)
		}
		inner := p.union()
		p.eat(")")
		return inner
	case "{":
		obj := &texpr{op: "object"}
		for p.peek() != "}" && p.peek() != "" {
			p.eat("readonly")
			if p.peek() == "[" { // index signature or brand
				for p.peek() != "]" && p.peek() != "" {
					p.next()
				}
				p.eat("]")
				p.eat("?") // a kind's mark is
				p.eat(":")
				p.union()
			} else {
				name := strings.Trim(p.next(), `"'`)
				p.eat("?")
				p.eat(":")
				obj.members = append(obj.members, tmember{name, p.union()})
			}
			if !p.eat(";") {
				p.eat(",")
			}
		}
		p.eat("}")
		return obj
	case "[":
		tup := &texpr{op: "tuple"}
		for p.peek() != "]" && p.peek() != "" {
			tup.args = append(tup.args, p.union())
			p.eat(",")
		}
		p.eat("]")
		return tup
	case "typeof", "keyof", "unique":
		p.primary()
		return &texpr{op: "name", name: "unknown"}
	default:
		if t != "" && (t[0] == '"' || t[0] == '\'' || t[0] == '`' || t[0] == '-' || unicode.IsDigit(rune(t[0]))) {
			return &texpr{op: "literal", name: t}
		}
		n := &texpr{op: "name", name: t}
		if p.eat("<") {
			for p.peek() != ">" && p.peek() != "" {
				n.args = append(n.args, p.union())
				p.eat(",")
			}
			p.eat(">")
		}
		return n
	}
}

// parseType reads a whole printed type.
func parseType(s string) *texpr {
	p := &tparser{toks: lex(s)}
	return p.union()
}

var intNames = map[string]string{"i8": "I8", "i16": "I16", "i32": "I32", "i64": "Int", "u8": "U8", "u16": "U16", "u32": "U32", "u64": "U64"}

// resolve turns parsed text into a compiler type. scope holds the type parameters in force.
func (r *registry) resolve(t *texpr, scope map[string]*Type) *Type {
	switch t.op {
	case "literal":
		if c := t.name[0]; c == '"' || c == '\'' || c == '`' {
			return &Type{K: tString, Enum: []string{strconv.Quote(strings.Trim(t.name, "\"'`"))}}
		}
		return simple(tFloat)
	case "tuple": // a record whose fields are its positions
		var fields []field
		for i, a := range t.args {
			fields = append(fields, field{ts: strconv.Itoa(i), typ: r.resolve(a, scope)})
		}
		return r.record(fields, nil)
	case "array", "index":
		return simple(tUnknown)
	case "func":
		inner := scope
		if len(t.params) > 0 {
			inner = map[string]*Type{}
			maps.Copy(inner, scope)
			// Go has no function value generic in itself: one is over `any`, and what comes out
			// is asserted back to the type the caller knows it has
			for _, p := range t.params {
				inner[p] = simple(tAny)
			}
		}
		f := &Type{K: tFunc, Ret: r.resolve(t.ret, inner)}
		for _, a := range t.args {
			f.Args = append(f.Args, r.resolve(a, inner))
		}
		return f
	case "object":
		return r.object(t.members, scope)
	case "inter":
		return r.intersection(t.args, scope)
	case "union":
		return r.unionOf(t.args, scope)
	}
	return r.name(t, scope)
}

// object finds or creates the record for an object type.
func (r *registry) object(members []tmember, scope map[string]*Type) *Type {
	var fields []field
	for _, m := range members {
		if m.name == "tag" && m.typ.op == "literal" {
			// a member of a union: find which one by its tag and field names. If no union has
			// such a case, it is a record with a field of that name
			if found := r.byTag(strings.Trim(m.typ.name, `"'`), members); found.K != tUnknown {
				return found
			}
			if !r.recordNamed(members) { // a case written where it is used, as an error often is
				if t, ok := r.inline([]*texpr{{op: "object", members: members}}, scope); ok {
					return t
				}
			}
		}
		fields = append(fields, field{m.name, r.resolve(m.typ, scope)})
	}
	return r.record(fields, nil)
}

// unionNames lists the unions to try for a tag: the program's own before the library's.
func (r *registry) unionNames() []string {
	var names []string
	for name := range r.unions {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int {
		switch {
		case r.own[a] && !r.own[b]:
			return -1
		case r.own[b] && !r.own[a]:
			return 1
		}
		return strings.Compare(a, b)
	})
	return names
}

// byTag finds which sum type a tagged object belongs to.
func (r *registry) byTag(tag string, members []tmember) *Type {
	names := r.unionNames()
	for _, name := range names {
		u := r.unions[name]
		for _, v := range u.variants {
			if v.tag != tag || len(v.fields) != len(members)-1 {
				continue
			}
			match := true
			for _, f := range v.fields {
				match = match && slices.ContainsFunc(members, func(m tmember) bool { return m.name == f.ts })
			}
			if match && len(u.params) == 0 {
				return named(tUnion, u.name)
			}
			if match {
				args := make([]*Type, len(u.params))
				for i := range args {
					args[i] = simple(tUnknown)
				}
				return &Type{K: tUnion, Name: u.name, Args: args}
			}
		}
	}
	return simple(tUnknown)
}

// intersection resolves refined and derived types to what they are at run time.
func (r *registry) intersection(parts []*texpr, scope map[string]*Type) *Type {
	// a kind's mark is all computed keys: once read it has no member, and changes nothing
	parts = slices.DeleteFunc(slices.Clone(parts), func(p *texpr) bool { return p.op == "object" && len(p.members) == 0 })
	if len(parts) == 1 {
		return r.resolve(parts[0], scope)
	}
	if parts[0].op == "name" {
		switch parts[0].name {
		case "Ord", "Show", "Eq":
			return of(tDerived, r.resolve(parts[0], scope).elem())
		}
	}
	// records merge (do-notation scopes); brands on numbers become the number's mark
	var fields []field
	var first *Type
	mark := ""
	for _, p := range parts {
		if p.op == "object" {
			for _, m := range p.members {
				switch {
				case strings.Contains(m.name, "nonZeroBrand"):
					mark = marked(mark, "nonzero")
				case strings.Contains(m.name, "naturalBrand"):
					mark = marked(mark, "natural")
				}
			}
		}
		t := r.resolve(p, scope)
		mark = marked(mark, t.Mark)
		switch {
		case t.K == tRecord:
			// C14.5: guard nil lookup for synthesized/library records in intersections.
			if rec := r.records[t.Name]; rec != nil {
				fields = append(fields, rec.fields...)
			}
		case t.K != tUnknown && first == nil:
			first = t
		}
	}
	if first == nil {
		return r.record(fields, nil)
	}
	if mark != first.Mark {
		first = first.copied()
		first.Mark = mark
	}
	return first
}

// marked joins two marks: not zero and not negative is positive.
func marked(a, b string) string {
	switch {
	case a == "" || a == b:
		return b
	case b == "":
		return a
	case a == "nonempty" || b == "nonempty":
		return "nonempty"
	}
	return "positive"
}

// unmarked is a type without any of its marks, at any depth.
func unmarked(t *Type) *Type {
	if t == nil {
		return nil
	}
	out := t.copied()
	out.Mark = ""
	for i, a := range out.Args {
		out.Args[i] = unmarked(a)
	}
	out.Ret = unmarked(out.Ret)
	return out
}

// unionOf resolves a union to a sum type, an option or a literal's base type.
func (r *registry) unionOf(parts []*texpr, scope map[string]*Type) *Type {
	if t, ok := r.inline(parts, scope); ok {
		return t
	}
	var types []*Type
	for _, p := range parts {
		if p.op == "name" && (p.name == "undefined" || p.name == "never") {
			continue
		}
		types = append(types, r.resolve(p, scope))
	}
	if len(types) == 0 {
		return simple(tNever)
	}
	result := types[0]
	for _, t := range types[1:] {
		switch {
		case result.K == tString && t.K == tString:
			// one of either's values, if both list theirs
			merged := &Type{K: tString}
			if result.Enum != nil && t.Enum != nil {
				merged.Enum = append(slices.Clone(result.Enum), t.Enum...)
				slices.Sort(merged.Enum)
				merged.Enum = slices.Compact(merged.Enum)
			}
			result = merged
		case same(result, t):
		case !result.known() && t.known():
			result = t
		case (result.K == t.K && (t.K == tOption || t.K == tResult || t.K == tList || t.K == tIO)) && !result.elem().known():
			result = t
		case result.K == t.K && (t.K == tOption || t.K == tResult || t.K == tList || t.K == tIO) && !t.elem().known():
		default:
			return &Type{K: tAny, Alts: types} // a union of unions, as error types are
		}
	}
	return result
}

// recordNamed reports a declared record with exactly these field names.
func (r *registry) recordNamed(members []tmember) bool {
	for _, rec := range r.records {
		if len(rec.fields) == len(members) && !slices.ContainsFunc(members, func(m tmember) bool {
			return !slices.ContainsFunc(rec.fields, func(f field) bool { return f.ts == m.name })
		}) {
			return true
		}
	}
	return false
}

// inline makes a union of tagged records written where it is used, with no `type` to name it,
// one of the program's unions: `(s: { tag: "a" } | { tag: "b" })`. One written the same way
// twice is one union.
func (r *registry) inline(parts []*texpr, scope map[string]*Type) (*Type, bool) {
	var cases []*variant
	var shape []string
	for _, p := range parts {
		if p.op != "object" {
			return nil, false
		}
		v := &variant{}
		for _, m := range p.members {
			if m.name == "tag" && m.typ.op == "literal" && strings.ContainsAny(m.typ.name[:1], "\"'") {
				v.tag = strings.Trim(m.typ.name, "\"'")
				continue
			}
			t := r.resolve(m.typ, scope)
			if !t.known() || hasParam(t) {
				return nil, false
			}
			v.fields = append(v.fields, field{m.name, t})
		}
		if v.tag == "" {
			return nil, false
		}
		var said []string
		for _, f := range v.fields {
			said = append(said, f.ts+":"+f.typ.String())
		}
		slices.Sort(said)
		cases, shape = append(cases, v), append(shape, v.tag+"("+strings.Join(said, ",")+")")
	}
	if len(cases) == 0 {
		return nil, false
	}
	// a declared union with these very cases is the one meant
	for _, name := range r.unionNames() {
		u := r.unions[name]
		if len(u.params) > 0 || len(u.variants) != len(cases) {
			continue
		}
		if !slices.ContainsFunc(cases, func(c *variant) bool {
			return !slices.ContainsFunc(u.variants, func(v *variant) bool {
				return v.tag == c.tag && len(v.fields) == len(c.fields)
			})
		}) {
			return named(tUnion, u.name), true
		}
	}
	slices.Sort(shape)
	key := fmt.Sprintf("Anon__%x", crc32.ChecksumIEEE([]byte(strings.Join(shape, "|"))))
	if r.unions[key] == nil {
		u := &union{name: key, variants: cases}
		for _, v := range cases {
			v.goName = key + "__" + goWord(v.tag)
		}
		r.unions[key] = u
	}
	return named(tUnion, key), true
}

// name resolves a named type, including the library's own.
func (r *registry) name(t *texpr, scope map[string]*Type) *Type {
	arg := func(i int) *Type {
		if i < len(t.args) {
			return r.resolve(t.args[i], scope)
		}
		return simple(tUnknown)
	}
	sizeArg := func() *Type {
		if len(t.args) > 0 && t.args[0].op == "literal" {
			return named(tInt, intNames[strings.Trim(t.args[0].name, `"'`)])
		}
		return named(tInt, "Int")
	}
	if p, ok := scope[t.name]; ok {
		return p
	}
	if r.kinds[t.name] != "" {
		return named(tKind, t.name)
	}
	if r.own[t.name] {
		return r.declared(t, scope)
	}
	if r.natives.types[t.name] {
		return named(tOpaque, t.name)
	}
	if r.natives.strings[t.name] {
		return simple(tString)
	}
	// computed types the checker prints by name rather than expanding
	switch t.name {
	case "ResultOf": // the union of every arm's result
		if len(t.args) == 1 && t.args[0].op == "object" {
			var returns []*texpr
			for _, m := range t.args[0].members {
				if m.typ.op == "func" {
					returns = append(returns, m.typ.ret)
				}
			}
			return r.unionOf(returns, scope)
		}
	case "ValueOf", "ItemOf", "SomeOf", "OkOf":
		if len(t.args) == 1 {
			return r.resolve(t.args[0], scope).elem()
		}
	}
	switch t.name {
	case "OptionKind", "ListKind", "IdKind":
		return named(tKind, strings.TrimSuffix(t.name, "Kind"))
	case "ConstKind":
		return &Type{K: tKind, Name: "Const", Args: []*Type{arg(0)}}
	case "Functor", "Monad":
		if k := arg(0); k.K == tKind {
			if r.kinds[k.Name] != "" {
				return named(tRecord, dictionaryType(k.Name))
			}
			return named(tOpaque, k.Name+"Monad")
		}
		return simple(tUnknown)
	case "Apply":
		switch k := arg(0); {
		case k.K == tKind && k.Name == "Option":
			return of(tOption, arg(1))
		case k.K == tKind && k.Name == "List":
			return of(tList, arg(1))
		case k.K == tKind && k.Name == "Id":
			return arg(1)
		case k.K == tKind && k.Name == "Const":
			return k.elem()
		case k.K == tKind && r.kinds[k.Name] != "":
			return r.applied(k.Name, arg(1))
		}
		return simple(tUnknown)
	case "Once", "Total":
		return arg(0)
	case "Extract", "Exclude": // some of a union's cases: held as the whole union is
		return arg(0)
	case "Secret":
		return of(tSecret, arg(0))
	case "Abstract": // erased: only the types know it is not its representation
		return arg(0)
	case "Stream":
		return of(tStream, arg(0))
	case "NoInfer":
		return arg(0)
	case "Service":
		return of(tService, arg(1))
	case "Newtype":
		return of(tNewtype, arg(0))
	case "Grammar":
		return of(tGrammar, arg(0))
	case "Regex":
		return of(tRegex, arg(0))
	case "Between":
		out := named(tInt, "Int")
		if len(t.args) == 2 && t.args[0].op == "literal" && t.args[1].op == "literal" {
			out.Range = t.args[0].name + ".." + t.args[1].name
		}
		return out
	case "Positive":
		out := named(tInt, "Int")
		out.Mark = "positive"
		return out
	case "HttpRoute":
		return named(tOpaque, "Route")
	case "HttpMethod":
		return simple(tString)
	case "PathParams":
		if len(t.args) == 1 && t.args[0].op == "literal" {
			return r.params(strings.Trim(t.args[0].name, `"'`))
		}
		return simple(tUnknown)
	case "number", "Finite", "Quantity":
		return simple(tFloat)
	case "string":
		return simple(tString)
	case "boolean", "true", "false":
		return simple(tBool)
	case "never":
		return simple(tNever)
	case "void", "Unit":
		return simple(tUnit)
	case "Int", "Fin":
		return named(tInt, "Int")
	case "Int32":
		return named(tInt, "I32")
	case "Byte":
		return named(tInt, "U8")
	case "Integer":
		return sizeArg()
	case "NonZero", "Natural":
		out := sizeArg()
		out.Mark = strings.ToLower(t.name)
		return out
	case "Option", "SomeCase", "NoneCase":
		return of(tOption, arg(0))
	case "Result", "OkCase", "ErrCase":
		out := of(tResult, arg(0))
		if t.name != "OkCase" {
			out.Fails = arg(1)
		}
		return out
	case "NonEmptyList":
		out := of(tList, arg(0))
		out.Mark = "nonempty"
		return out
	case "List", "Vec":
		return of(tList, arg(0))
	case "Dict":
		return of(tDict, arg(0), arg(1))
	case "IO":
		return of(tIO, arg(0))
	case "Main":
		return of(tIO, simple(tUnit))
	case "STM":
		return of(tSTM, arg(0))
	case "Fiber":
		return of(tFiber, arg(0))
	case "Channel":
		return of(tChannel, arg(0))
	case "Ref":
		return of(tRef, arg(0))
	case "Schema":
		return of(tSchema, arg(0))
	case "Refinement":
		return of(tRefinement, arg(0))
	case "Readonly":
		return arg(0)
	case "Refined":
		out := *arg(0)
		if len(t.args) > 1 && t.args[1].op == "literal" {
			out.Checked = strings.Trim(t.args[1].name, `"'`)
		}
		return &out
	case "Ord":
		return of(tOrd, arg(0))
	case "Eq":
		return of(tEq, arg(0))
	case "Show":
		return of(tShow, arg(0))
	case "Scope":
		return named(tOpaque, "Scope")
	case "Reader", "Writer":
		return named(tOpaque, "File")
	case "Untrusted":
		return named(tOpaque, "Untrusted")
	case "Database":
		return named(tOpaque, "Database")
	case "Lexer":
		return named(tOpaque, "Lexer")
	case "Lexeme", "ParseError":
		return named(tRecord, "rt."+t.name)
	case "Request", "Response":
		return named(tRecord, "rt."+t.name)
	}
	return r.declared(t, scope)
}

// pathNames lists the `:name` segments of a route pattern.
func pathNames(pattern string) (out []string) {
	for segment := range strings.SplitSeq(pattern, "/") {
		if name, ok := strings.CutPrefix(segment, ":"); ok {
			out = append(out, name)
		}
	}
	return out
}

// params is the record a route pattern such as `/users/:id` captures.
func (r *registry) params(pattern string) *Type {
	var fields []field
	for _, name := range pathNames(pattern) {
		fields = append(fields, field{name, simple(tString)})
	}
	return r.record(fields, nil)
}

// declared resolves a name that stands for a union, record or alias.
func (r *registry) declared(t *texpr, scope map[string]*Type) *Type {
	arg := func(i int) *Type {
		if i < len(t.args) {
			return r.resolve(t.args[i], scope)
		}
		return simple(tUnknown)
	}
	if u, ok := r.unions[t.name]; ok {
		res := named(tUnion, u.name)
		for i := range u.params {
			res.Args = append(res.Args, arg(i))
		}
		return res
	}
	if rec, ok := r.records[t.name]; ok {
		res := named(tRecord, rec.name)
		for i := range rec.params {
			res.Args = append(res.Args, arg(i))
		}
		return res
	}
	if src, ok := r.aliases[t.name]; ok {
		if r.opening[t.name] { // `type J = Int | List<J>`: J inside J is held as any value
			return simple(tAny)
		}
		r.opening[t.name] = true
		defer delete(r.opening, t.name)
		return r.resolve(parseType(src), scope)
	}
	if a, ok := r.generic[t.name]; ok && !r.opening[t.name] {
		inner := maps.Clone(scope)
		if inner == nil {
			inner = map[string]*Type{}
		}
		for i, p := range a.params {
			inner[p] = arg(i)
		}
		r.opening[t.name] = true
		defer delete(r.opening, t.name)
		return r.resolve(parseType(a.source), inner)
	}
	return simple(tUnknown)
}

// alias is a generic name for a type that needs no declaration in Go.
type alias struct {
	params []string
	source string
}
