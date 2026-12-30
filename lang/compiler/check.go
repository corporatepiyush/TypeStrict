// Our rules, on top of TypeScript's. They can only reject more, never accept what tsc refuses.
package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The language is an allow-list: syntax that is not listed here does not exist.
var allowed = map[int]bool{}

// init lists the syntax the language allows; anything else TypeScript accepts is refused.
func init() {
	for _, k := range []int{kEndOfFile, kNumber, kString, kLess, kGreater, kLessEq, kGreaterEq, kEquals3, kNotEq3,
		kArrow, kPlus, kMinus, kStar, kSlash, kAndAnd, kOrOr, kQuestion, kColon, kIdentifier, kExport, kFalse, kTrue,
		kBooleanKw, kReadonlyKw, kNumberKw, kStringKw, kPropertySig, kParameter, kTypeRef, kFunctionType,
		kTypeLiteral, kUnionType, kLiteralType, kObjectLit, kPropAccess, kCall, kParen, kArrowFn, kPrefixUnary, kWhole,
		kBinary, kConditional, kBlock, kVarStmt, kExprStmt, kReturn, kVarDecl, kVarDeclList, kTypeAlias,
		kPropAssign, kShorthand, kSourceFile,
		kFunctionExpr, kYield,
		kImportDecl, kImportClause, kNamespaceImport, kNamedImports, kImportSpecifier, kQualifiedName,
		kObjectBind, kArrayBind, kOmitted, kBinding, kTemplate, kTemplateSpan, kTemplateHead, kTemplateMid, kTemplateTail, kPlainText, kSpread,
		169, 194, 187, 190, 199, 189, 145, // type parameters, A & B, typeof in types, tuples, keyof, T[], never
		195, 196, 197, 200, 201, 204, 205} { // types computed from types: conditional, infer, (T), T[K], mapped, template
		allowed[k] = true
	}
	// written for tuples only, which `values` holds to their types
	allowed[kArrayLit], allowed[kElement] = true, true
}

// Names the prelude owns: a program may not redefine them.
var declaration = regexp.MustCompile(`(?m)^(?:declare )?(?:const|function|type|interface) (\w+)`)

// Helpers whose names a program may well want for itself. Its own definition wins. Nothing
// the checker relies on is in this list.
var shadowable = map[string]bool{"select": true, "database": true, "Request": true, "Response": true, "int32": true,
	"byte": true, "filled": true, "generate": true, "uint32": true, "uint64": true, "get": true, "post": true, "done": true, "sum": true, "route": true, "router": true, "collect": true, "somes": true,
	"field": true, "validate": true, "together": true, "counterexample": true, "hole": true,
	"exists": true, "remove": true, "listFiles": true, "foldLines": true,
	"secret": true, "positive": true, "once": true, "ratio": true, "range": true, "text": true, "join": true,
	"Secret": true,
	"schema": true, "between": true,
	"anything": true, "either": true, "view": true,
	"stream": true, "countFrom": true, "iterate": true, "unfold": true,
	"show": true, "lexer": true, "skip": true, "always": true, "choice": true, "optional": true, "many": true, "many1": true,
	"sepBy": true, "sepBy1": true, "enclosed": true, "chainLeft": true, "recursive": true}

// The library does not change while we compile, and every module and pass asks: read it once.
var reservedCache = map[string]map[string]bool{}

// reservedNames collects the prelude's names, which programs may not redefine.
func reservedNames(root string) map[string]bool {
	if names, ok := reservedCache[root]; ok {
		return names
	}
	names := map[string]bool{}
	reservedCache[root] = names
	files, err := filepath.Glob(filepath.Join(root, "prelude", "*.d.ts"))
	check(err)
	for _, f := range files {
		src, err := os.ReadFile(f)
		check(err)
		for _, m := range declaration.FindAllStringSubmatch(string(src), -1) {
			if !shadowable[m[1]] && !library.functions[m[1]] && !library.constants[m[1]] {
				names[m[1]] = true
			}
		}
	}
	names["Symbol"] = true // there only so that `yield` type-checks
	return names
}

// ruleChecker enforces what the language forbids beyond what TypeScript's types can express.
type ruleChecker struct {
	*program
	errors   []string
	reserved map[string]bool
	bundled  bool              // modules joined: their names have been checked, then moved apart
	aliases  map[string]string // what each of the program's type names stands for
}

// fail records an error at a node and carries on, so one run reports them all.
func (c *ruleChecker) fail(n *node, format string, args ...any) {
	c.errors = append(c.errors, fmt.Sprintf("%s error: %s", c.where(n.pos), typeNoise.Replace(fmt.Sprintf(format, args...))))
}

// directives refuses comments that switch the type checker off (`C7`) and user-authored
// compiler-internal names (`__c`, `__regex`, etc.) on raw pre-rewrite user source (`C6`).
func (c *ruleChecker) directives() {
	c.errors = append(c.errors, scanTSCommentDirectives(c.text)...)
	c.errors = append(c.errors, scanUserInternalNames(c.text)...)
}

// forbidden applies only the rules that need no types.
func forbidden(root string, p *program) []string {
	c := &ruleChecker{program: p, reserved: reservedNames(root)}
	c.directives()
	c.syntax(p.tree.root)
	for _, s := range p.tree.root.kids {
		if fromLibrary(s) {
			c.libraryImport(s)
		}
	}
	return c.errors
}

// rules returns every violation in a program, before any code is generated.
func rules(root string, p *program, bundled bool) []string {
	c := &ruleChecker{program: p, reserved: reservedNames(root), bundled: bundled}
	c.directives()
	c.syntax(p.tree.root)
	if len(c.errors) == 0 {
		c.values(p.tree.root)
		c.scopes(p.tree.root, map[string]bool{})
		c.initialised()
		c.grammars()
		c.once(p.tree.root)
		c.totals()
		c.relations()
	}
	return c.errors
}

// namesKind reports a type that is one of the library's kinds or one this file declares.
func (c *ruleChecker) namesKind(n *node) bool {
	said, _, _ := strings.Cut(c.sourceOf(n), "<")
	if said == "OptionKind" || said == "ListKind" || said == "IdKind" || said == "ConstKind" {
		return true
	}
	return slices.ContainsFunc(c.tree.root.kids, func(s *node) bool {
		if s.kind != kInterface {
			return false
		}
		name, _, ok := readKind(c.sourceOf(s))
		return ok && name == said
	})
}

// insideStep reports a `yield*` of a monad's `Do` that is not the whole value of a statement.
func insideStep(n *node) bool {
	at := n
	for at.parent != nil && at.parent.kind != kBlock {
		at = at.parent
	}
	block := at.parent
	if block == nil || block.parent.kind != kFunctionExpr {
		return false
	}
	call := block.parent.parent
	if call.kind != kCall || call.kids[0].text != "Do" || len(callArgs(call)) != 2 {
		return false // a `Do` of the library's own steps may hold them anywhere sure to run once
	}
	return yielded(at) != n.kids[len(n.kids)-1]
}

// syntax refuses constructs outside the language, naming what to write instead.
func (c *ruleChecker) syntax(n *node) {
	switch {
	case n.kind == kInterface:
		if _, _, ok := readKind(c.sourceOf(n)); !ok || n.parent.kind != kSourceFile {
			c.fail(n, "%s", refused[kInterface])
		}
		return // its parts are type syntax `tsc` alone reads
	// a kind is an argument to a type, never the type of a value
	case n.kind == kTypeRef && n.parent.kind != kTypeRef && n.parent.kind != kCall && c.namesKind(n):
		c.fail(n, "`%s` names a kind, not the type of a value: it goes where a kind is asked for, as in `Monad<%s>`", c.sourceOf(n), c.sourceOf(n))
	case !allowed[n.kind]:
		message, known := refused[n.kind]
		if !known {
			message = unknownSyntax(c.sourceOf(n))
		}
		c.fail(n, "%s", message)
		return
	case n.kind == kPrefixUnary && n.op != kNot && n.op != kMinus:
		if text := c.sourceOf(n); strings.HasPrefix(text, "++") || strings.HasPrefix(text, "--") {
			c.fail(n, "%s", refused[45])
		} else {
			c.fail(n, "the only signs before a value are `-` and `!`: there is no `+x` or `~x`")
		}
	case n.kind == kQuestion && n.parent.kind != kConditional:
		c.fail(n, "optional values do not exist; use Option")
	case n.kind == kIdentifier && !c.bundled && strings.Contains(n.text, "__") && n.text != chainOpener && !internalName(n):
		c.fail(n, "a name holds letters, digits and single underscores, not `%s`", n.text)
	case n.kind == kIdentifier && n.text == "regex" && n.parent.kind == kCall && n.parent.kids[0] == n:
		// one that was read is `__regex` by now
		if args := callArgs(n.parent); len(args) == 1 && (args[0].kind == kString || args[0].kind == kPlainText) {
			if _, wrong := readRegex(args[0].text); wrong != "" {
				c.fail(args[0], "%s", wrong)
				return
			}
		}
		c.fail(n, "a regular expression is written as a literal, `regex(\"...\")`, so that it can be checked")
		return
	case n.kind == kIdentifier && n.text == "Symbol":
		c.fail(n, "`Symbol` belongs to the prelude")
	case n.kind == kFunctionExpr && !doBody(n):
		c.fail(n, "`function` exists only as a block: `Do(function* () { ... })`")
	case n.kind == kYield && n.child(kStar) == nil:
		c.fail(n, "a step is written `yield* e`, with the star")
	case n.kind == kYield && !doStep(n):
		c.fail(n, "a `yield*` stands where it is sure to run once: not in a branch of `?:`, after `&&` or `||`, or inside another function")
	case n.kind == kYield && insideStep(n):
		c.fail(n, "write the step on its own first: `const x = yield* bind(...)`")
	case n.kind == kIdentifier && n.text == "undefined":
		c.fail(n, "`undefined` does not exist; use Option")
	case n.kind == kVarDeclList && n.flags&2 == 0:
		c.fail(n, "only `const` exists; values never change")
	case n.kind == kVarDeclList && len(n.kids) != 1: // C10: disallow `const a = 1, b = 2;` multi-declarators
		c.fail(n, "declare one constant per `const` statement")
	case n.kind == kBinding && !plainBinding(c.sourceOf(n), n):
		c.fail(n, "a pattern names fields: `{ a, b: c }`; there are no defaults and no rest")
	case n.kind == kVarDecl:
		if name := n.kids[0]; c.reserved[name.text] {
			c.fail(n, "`%s` belongs to the prelude", name.text)
		}
		if fn := n.child(kArrowFn); fn != nil {
			c.signature(fn)
		}
	case n.kind == kParameter && len(n.kids) > 1 && c.assigned(n.kids[len(n.kids)-2], n.kids[len(n.kids)-1]):
		c.fail(n, "a parameter has no default value; every call says what it passes")
	case n.kind == kTypeRef && n.kids[0].text == "Total" && !promise(n):
		c.fail(n, "`Total<R>` is written only as the result of a top-level function; elsewhere nothing would check it")
	case n.kind == kTypeAlias:
		if name := n.child(kIdentifier); c.reserved[name.text] {
			c.fail(n, "`%s` belongs to the prelude", name.text)
		}
	}
	for _, k := range n.kids {
		c.syntax(k)
	}
}

// assigned reports an `=` between two parts of a declaration.
func (c *ruleChecker) assigned(before, after *node) bool {
	return strings.HasPrefix(fromUnits(c.program.source[c.skipTrivia(before.end):after.end]), "=")
}

// relations refuses a logic relation that refers to itself where the reference is evaluated
// at once: building the goal would then never end.
func (c *ruleChecker) relations() {
	for _, s := range c.tree.root.kids {
		if s.kind != kVarStmt {
			continue
		}
		d := s.child(kVarDeclList).child(kVarDecl)
		fn := d.kids[len(d.kids)-1]
		if fn.kind != kArrowFn {
			continue
		}
		if result := parts(fn).result; result == nil || c.sourceOf(result) != "Goal" {
			continue
		}
		name := d.kids[0].text
		var visit func(n *node)
		visit = func(n *node) {
			if n.kind == kArrowFn { // waits to be asked
				return
			}
			if n.kind == kIdentifier && n.text == name && isReference(n) {
				c.fail(n, "`%s` refers to itself at once, so building the goal would never end; put the recursive call under `fresh` or `delayed`", name)
			}
			for _, k := range n.kids {
				visit(k)
			}
		}
		visit(parts(fn).body)
	}
}

// promise reports the result type of a top-level function, where `Total` is checked.
func promise(n *node) bool {
	fn := n.parent
	return fn.kind == kArrowFn && parts(fn).result == n && fn.parent.kind == kVarDecl &&
		fn.parent.parent.parent.kind == kVarStmt && fn.parent.parent.parent.parent.kind == kSourceFile
}

// plainBinding reports `name` or `field: name`.
func plainBinding(source string, n *node) bool {
	switch len(n.kids) {
	case 0: // the gap in `[, b]`: a part not named
		return n.parent != nil && n.parent.kind == kArrayBind
	case 1:
		return true
	case 2:
		return n.kids[0].kind == kIdentifier && strings.Contains(source, ":") && !strings.Contains(source, "=")
	}
	return false
}

// A named function states its parameter types and its result type.
func (c *ruleChecker) signature(fn *node) {
	// `const f: F<Int> = (a) => a`: the constant's type says both
	if decl := fn.parent; decl != nil && decl.kind == kVarDecl && slices.ContainsFunc(decl.kids, func(k *node) bool { return slices.Contains(typeNodes, k.kind) }) {
		return
	}
	for _, p := range fn.kids {
		if p.kind == kParameter && len(p.kids) < 2 {
			c.fail(p, "parameter `%s` needs a type", p.kids[0].text)
		}
	}
	arrow := slices.IndexFunc(fn.kids, func(k *node) bool { return k.kind == kArrow })
	// A do-block's type is worked out from its steps, errors and effects included.
	if body := fn.kids[len(fn.kids)-1]; (arrow < 1 || fn.kids[arrow-1].kind == kParameter) && !isDo(body) {
		c.fail(fn, "a named function needs a result type")
	}
}

var typeNodes = []int{145, 169, 194, 187, 190, 199, 189, 195, 196, 197, 200, 201, 204, kTypeAlias, kTypeRef, kFunctionType, kTypeLiteral, kUnionType, kLiteralType, kVoidKw, kBooleanKw, kNumberKw, kStringKw}

// values applies the rules that need the checker's types.
func (c *ruleChecker) values(n *node) {
	if slices.Contains(typeNodes, n.kind) || n.kind == kImportDecl {
		return
	}
	switch n.kind {
	case kCall: // `===` between data, as it has been rewritten by now
		if callee := n.kids[0]; callee.kind == kIdentifier && (callee.text == "__same" || callee.text == "__flat") {
			for _, side := range callArgs(n) {
				if k := unparen(side).kind; k == kObjectLit || k == kArrayLit {
					c.fail(side, "`tsc` takes a comparison with a written-out record or tuple for a mistake: give it a name first")
				}
			}
		}
	case kArrayLit:
		if !tupleText(c.expanded(c.typeOf(n).ID)) {
			c.fail(n, "%s", refused[kArrayLit])
		}
		if slices.ContainsFunc(n.kids, func(k *node) bool { return k.kind == kOmitted }) {
			c.fail(n, "a tuple names every part it has: `[a, b]`")
		}
	case kElement:
		// a kind's marked value prints by its alias's name: `tsc` has checked the index there
		if said := c.expanded(c.typeOf(n.kids[0]).ID); !tupleText(said) && !strings.Contains(said, "atKind") || n.kids[len(n.kids)-1].kind != kNumber && n.kids[len(n.kids)-1].kind != kWhole {
			c.fail(n, "%s", refused[kElement])
		}
	}
	switch n.kind {
	case kCall, kIdentifier, kPropAccess, kConditional, kBinary, kParen, kObjectLit, kPrefixUnary:
		if n.kind != kIdentifier || isReference(n) { // a name being introduced has no value yet
			c.present(n)
		}
	case kTemplateSpan:
		s := c.typeString(c.typeOf(n.kids[0]).ID)
		if p := c.primitiveOf(n.kids[0]); p != "string" && p != "number" && p != "boolean" && !c.shows(n.kids[0]) {
			c.fail(n, "a template takes text, numbers, booleans and what has `.show()`, not `%s`; %s", brief(s), printable(brief(s)))
		}
	case kFunctionExpr:
		body := n.kids[len(n.kids)-1]
		if len(body.kids) == 0 || body.kids[len(body.kids)-1].kind != kReturn {
			c.fail(n, "a do-block ends with `return`; return `unit` when there is nothing to say")
		}
	case kExprStmt:
		if step := n.kids[0]; step.kind == kYield {
			// `ignore(yield* e)` is a call, and is checked as one below
			// a step that never gives a value has none to lose
			if s := c.typeString(c.typeOf(step).ID); s != "Unit" && s != "never" {
				c.fail(n, "the value of this step (`%s`) is dropped; use it under a name, or write `ignore(yield* ...)`", brief(s))
			}
		} else if t := c.typeOf(step); t.Flags&flagVoid == 0 && !isIgnore(step) {
			c.fail(n, "the `%s` here is dropped, so it never happens or is never read; use it, or write `ignore(...)`", brief(c.typeString(t.ID)))
		}
	}
	if isBlockCall(n) {
		c.fail(n, "nothing says what this `Do` is: it has no step that decides, so give it a type, as in `const x: IO<Int> = Do(...)`")
		return
	}
	switch n.kind {
	case kConditional:
		c.boolean(n.kids[0])
	case kPrefixUnary:
		if n.op == kNot {
			c.boolean(n.kids[0])
		}
	case kBinary:
		left, op, right := n.kids[0], n.kids[1].kind, n.kids[2]
		switch op {
		case kAndAnd, kOrOr:
			c.boolean(left)
			c.boolean(right)
		case kEquals3, kNotEq3:
			c.operands(left, right, "number", "string", "boolean")
		case kPlus, kLess, kGreater, kLessEq, kGreaterEq:
			c.operands(left, right, "number", "string")
		}
	}
	for _, k := range n.kids {
		c.values(k)
	}
}

// present refuses any value that could be missing or untyped.
func (c *ruleChecker) present(n *node) {
	t := c.typeOf(n)
	if t.Flags&flagVoid != 0 {
		// A call that returns nothing may stand alone, or be a function's whole result.
		if up := n.parent.kind; up != kExprStmt && up != kArrowFn && up != kReturn {
			c.fail(n, "this returns nothing and cannot be used as a value")
		}
		return
	}
	for _, m := range c.members(t) {
		if m.Flags&(flagAny|flagUnknown|flagUndefined|flagNull) != 0 {
			c.fail(n, "the type `%s` can be missing or untyped", c.typeString(t.ID))
			return
		}
	}
}

// primitive reduces literal types to their base, so `"a"` and `string` compare as one kind.
func primitive(s string) string {
	switch {
	case s == "true" || s == "false" || s == "boolean":
		return "boolean"
	case strings.HasPrefix(s, `"`), strings.HasPrefix(s, "`"):
		return "string"
	case s != "" && strings.ContainsRune("-0123456789", rune(s[0])):
		return "number"
	}
	return s
}

// primitiveOf names the one kind of plain value a node holds, seeing through aliases: a
// union of literals such as `type Color = "red" | "green"` is a string.
func (c *ruleChecker) primitiveOf(n *node) string {
	t := c.typeOf(n)
	// an operand of a bounded type parameter is of the kind its bound is
	if bareName.MatchString(c.typeString(t.ID)) {
		if limit, ok := c.bound(t); ok {
			t = limit
		}
	}
	kind := ""
	for _, m := range c.members(t) {
		k := primitive(c.typeString(m.ID))
		// a marked number, such as `Finite`, is still a number
		if base, marks, ok := strings.Cut(c.expanded(m.ID), " & "); ok && strings.HasPrefix(marks, "{ readonly [") {
			k = primitive(base)
		}
		if kind != "" && kind != k {
			return c.typeString(t.ID)
		}
		kind = k
	}
	return kind
}

// shows reports a value that can say what it is, as every integer and a duration can.
func (c *ruleChecker) shows(n *node) bool {
	t := c.typeOf(n)
	for _, m := range c.members(t) {
		said := c.typeString(m.ID) + " " + c.expanded(m.ID)
		if !strings.Contains(said, `Integer<"`) && !strings.Contains(said, "Duration") {
			return false
		}
	}
	return true
}

// boolean requires conditions to be real booleans: no truthiness.
func (c *ruleChecker) boolean(n *node) {
	if s := c.typeString(c.typeOf(n).ID); c.primitiveOf(n) != "boolean" {
		c.fail(n, "a condition must be `boolean`, not `%s`; compare it, as in `x === y`", brief(s))
	}
}

// operands requires both sides of an operator to be the same kind, so nothing is silently converted.
func (c *ruleChecker) operands(left, right *node, kinds ...string) {
	a, b := c.typeString(c.typeOf(left).ID), c.typeString(c.typeOf(right).ID)
	if k := c.primitiveOf(left); k != c.primitiveOf(right) || !slices.Contains(kinds, k) {
		c.fail(left, "this operator needs two of the same kind (%s), not `%s` and `%s`", strings.Join(kinds, " or "), brief(a), brief(b))
	}
}

// isFunction reports either way of writing a function value.
func isFunction(n *node) bool { return n.kind == kArrowFn || n.kind == kFunctionExpr }

// isDo reports a `Do` block, inside which `yield*` is allowed.
func isDo(n *node) bool {
	return n.kind == kCall && n.kids[0].kind == kIdentifier && doForms[n.kids[0].text] && len(n.kids) == 2 && n.kids[1].kind == kFunctionExpr
}

// isIgnore reports the explicit discard of a result that would otherwise be an error.
func isIgnore(n *node) bool {
	return n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == "ignore"
}

var doForms = map[string]bool{"__": true, "__io": true, "__result": true, "__option": true, "__transaction": true}

// internalName reports a name the compiler itself put where it is called.
func internalName(n *node) bool {
	if n.text == "__regex" {
		return true
	}
	if up := n.parent; up.kind == kPropAccess && up.kids[1] == n && slices.Contains(slices.Collect(maps.Values(integerMethods)), n.text) {
		return true
	}
	return (n.text == "__same" || n.text == "__flat" || doForms[n.text]) && n.parent.kind == kCall && n.parent.kids[0] == n
}

// doBody reports `function* () { ... }` written as the argument of a do form.
func doBody(n *node) bool {
	up := n.parent
	if up.kind != kCall || up.kids[0].kind != kIdentifier || n.child(kStar) == nil || n.child(kIdentifier) != nil || n.child(kBlock) == nil {
		return false
	}
	if args := callArgs(up); up.kids[0].text == "Do" { // over a dictionary: the block takes its step's name
		return len(args) == 2 && args[1] == n && n.child(kParameter) != nil
	}
	return doForms[up.kids[0].text] && n.child(kParameter) == nil
}

// doStep reports a `yield*` somewhere in a statement of a do-block where it is certain to run
// once: not in a branch of `?:`, not on the right of `&&` or `||`, not inside a function.
func doStep(n *node) bool {
	if n.child(kStar) == nil {
		return false
	}
	for x := n; x.parent != nil; x = x.parent {
		up := x.parent
		switch {
		case up.kind == kBlock:
			return up.parent.kind == kFunctionExpr
		case up.kind == kArrowFn || up.kind == kFunctionExpr:
			return false
		case up.kind == kConditional && up.kids[0] != x:
			return false
		case up.kind == kBinary && up.kids[0] != x && (up.kids[1].kind == kAndAnd || up.kids[1].kind == kOrOr):
			return false
		case up.kind == kCall && up.kids[0] != x: // C15: .orElse(arg) evaluates arg lazily, so yield* cannot stand inside it
			if _, _, args, ok := isCall(up, "orElse"); ok && len(args) == 1 && args[0] == x {
				return false
			}
		}
	}
	return false
}

// tupleText reports a type written as a tuple, `[Int, string]`.
func tupleText(said string) bool {
	return strings.HasPrefix(strings.TrimPrefix(said, "readonly "), "[")
}
