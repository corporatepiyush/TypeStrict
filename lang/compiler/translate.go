// tsc's messages are about TypeScript's machinery. These say what is wrong in the terms of
// this language, using the detail tsc attaches to each: the chain of reasons and where the
// expected type came from.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// How much a message says: a rule the library states, an ordinary mistake, or something that
// only follows from another mistake. Only the most telling rank present is shown.
const (
	stated = iota
	plainly
	consequence
)

// What `match(v)...end()` was left with, which is an example of a value nothing handles.
var notHandled = regexp.MustCompile(`of type 'NotHandled<(.*)>'\.`)

// A requirement left in a program's effects.
var needed = regexp.MustCompile(`Uses<"((?:[^"\\]|\\.)*)"`)

// The prelude states its own rules as types that no value has: CompileError<"why">.
var ruleInType = regexp.MustCompile(`(?:CompileError|SqlError)<"((?:[^"\\]|\\.)*)">`)

var quoted = regexp.MustCompile(`'([^']*)'`)

// explain orders the checker's diagnostics so the cause comes before its consequences.
func explain(p *program, file string, diagnostics []diagnostic) []string {
	var ranked [3][]string
	for _, d := range diagnostics {
		where := beside(p.path, d.FileName)
		if d.FileName == "" || strings.EqualFold(d.FileName, p.path) {
			where = p.where(d.Pos)
		} else if src, err := os.ReadFile(d.FileName); err == nil && strings.HasSuffix(d.FileName, ".ts") {
			other := program{source: toUnits(string(src))}
			where += ":" + other.where(d.Pos)
		}
		for _, m := range translate(p, d) {
			line := where + " error: " + plainTypes(m.text)
			if !slices.Contains(ranked[m.rank], line) {
				ranked[m.rank] = append(ranked[m.rank], line)
			}
		}
	}
	for _, messages := range ranked {
		if len(messages) > 0 {
			return messages
		}
	}
	return nil
}

// libraryTypes are how the library's own machinery prints, and what a message says instead.
var libraryTypes = []struct {
	name *regexp.Regexp
	said string
}{
	{regexp.MustCompile("`Arms<[^`]*`"), "this `match`"},
	// the result of a `match` with a mistake in it is no type the program knows, on either side
	{regexp.MustCompile("expected `[^`]*ResultOf<[^`]*`, but this is `[^`]*` \\(inside them, `undefined` is not `([^`]*)`\\)"), "a `match` here gives nothing, where `$1` is needed"},
	{regexp.MustCompile("`[^`]*(ResultOf<|ArmValue)[^`]*`"), "`what the arms give`"},
	// only a quantity asks for an object of its type argument
	{regexp.MustCompile("`[^`]*` does not fit here: a `object` is needed"), "a quantity's type says its dimensions, as in `Quantity<{ m: 1 }>` or `Quantity<{ m: 1; s: -1 }>`"},
	// `match()` with nothing in it gives nothing
	{regexp.MustCompile("expected `[^`]*`, but this is `what the arms give` \\(inside them, `undefined`.*"), "`match` takes a value and its cases: `match(v, { ... })`"},
}

// plainTypes writes a message's types as the program could have written them.
func plainTypes(text string) string {
	for _, t := range libraryTypes {
		text = t.name.ReplaceAllString(text, t.said)
	}
	return caseNames.Replace(text)
}

// message is one explanation and how close to the cause it is.
type message struct {
	rank int
	text string
}

// reasons is a diagnostic and everything tsc gives as why, outermost first.
func reasons(d diagnostic) []string {
	out := []string{d.Text}
	for _, c := range d.Chain {
		out = append(out, reasons(c)...)
	}
	return out
}

// anyHas reports that one of the reasons says this.
func anyHas(reasons []string, word string) bool {
	return slices.ContainsFunc(reasons, func(r string) bool { return strings.Contains(r, word) })
}

// translate rewrites a TypeScript diagnostic in the language's own terms.
func translate(p *program, d diagnostic) []message {
	say := func(rank int, format string, args ...any) []message {
		return []message{{rank, fmt.Sprintf(format, args...)}}
	}
	// Several forms of one operator: what the general one, tried last, found wrong is the reason
	// two forms of one operator: what the last one tried found wrong is the reason
	if d.Code == 2769 {
		for _, last := range d.Chain {
			if last.Code == 2770 && len(last.Chain) > 0 {
				return translate(p, last.Chain[0])
			}
		}
	}
	why := reasons(d)
	// a do-block in which one step is of another sort than the block
	if strings.Contains(d.Text, "Generator<") && strings.Contains(d.Text, "DoIO<") && (strings.Contains(d.Text, "DoAbsent") || strings.Contains(d.Text, "DoFail<")) {
		return say(stated, "a `yield*` here takes an `Option` or a `Result` inside an `IO` block: take its value first, with `match` or `.orElse(...)`")
	}
	if d.Code == 2493 {
		return say(plainly, "this tuple has no such position")
	}
	before := fromUnits(p.source[:min(d.Pos, len(p.source))])
	switch {
	// a monad's steps are its own: nothing else can be waited for among them
	case anyHas(why, "MonadStep<") && anyHas(why, "Target signature provides too few arguments"):
		return say(stated, "`Do(monad, function* (bind) { ... })`: the block takes one name, its step's")
	case anyHas(why, "MonadStep<") && (anyHas(why, "'next(...)'") || anyHas(why, "DoIO<") || anyHas(why, "DoSTM") || anyHas(why, "DoAbsent") || anyHas(why, "DoFail<")):
		return say(stated, "a step of this `Do` is `yield* bind(value)` with a value of its monad; an `IO`, `Option` or `Result` step belongs to `Do(function* () { ... })`")
	// a do-block of one kind holding a step of the other
	case strings.Contains(d.Text, "DoSTM") && strings.Contains(d.Text, "DoIO<"):
		if insideTransaction.MatchString(before) {
			return say(stated, "an `IO` effect cannot run inside a transaction: a transaction may be retried")
		}
		return say(stated, "a step of a transaction is run by `atomically`: `yield* atomically(cell.read())`")
	case d.Code == 1214:
		return say(stated, "a `yield*` belongs to the `Do` it is written in; a function handed on starts its own: `(x) => Do(function* () { ... })`")
	case d.Code == 2872 || d.Code == 2873:
		return say(plainly, "`!`, `&&`, `||` and conditions take a `boolean`")
	case d.Code == 2571 && (strings.Contains(before, "withVec(") || strings.HasPrefix(fromUnits(p.source[min(d.Pos, len(p.source)):]), "withVec(")):
		return say(stated, "the vector cannot leave `withVec`, where its length has a name: work with it inside, and give back something else")
	case slices.ContainsFunc(why, func(text string) bool { return strings.Contains(text, "this case can never match") }) && bareSubject.MatchString(before):
		return say(stated, "a bare `[a, b]` is read as a list, not a tuple; give it a type first, `const pair: [Int, Int] = [a, b]`, and match that")
	}
	if cases := tagsIn.FindAllStringSubmatch(d.Text, -1); (d.Code == 2741 || d.Code == 2367) && len(cases) == 2 && cases[0][1] != cases[1][1] {
		return say(plainly, "`tsc` knows these to be different cases, `%s` and `%s`, so the answer is always the same; compare values whose case can vary", cases[0][1], cases[1][1])
	}
	// a new name that hides what its own value is made from: said alone, the rest follows from it
	if d.Code == 7022 {
		name, _, _ := strings.Cut(strings.TrimPrefix(d.Text, "'"), "'")
		return say(stated, "`%s` is defined from itself: the new name hides the `%s` meant on the right; choose another name", name, name)
	}
	// a `[a, b]` that nothing says is a tuple is a list to `tsc`, and its parts may be missing
	if d.Code == 18048 || d.Code == 4104 {
		return say(plainly, "a `[a, b]` written where no type says so is read as a list, not a tuple; give the type, as in `iterate<[Int, Int]>(...)`")
	}
	// `=> { a: 1 }` is a block to `tsc`, which then asks for a `;`
	if d.Code == 1005 && blockOfFields.MatchString(fromUnits(p.source[:min(d.Pos, len(p.source))])) {
		return say(plainly, "`=> {` begins a block; to give back a record, wrap it: `=> ({ a: 1 })`")
	}
	// only a do-block with no `return` makes an effect of `void`
	if slices.ContainsFunc(why, func(text string) bool { return strings.Contains(text, "IO<void") || strings.Contains(text, "STM<void") }) {
		return say(plainly, "a do-block ends with `return`; return `unit` when there is nothing to say")
	}
	if left := notHandled.FindStringSubmatch(d.Text); left != nil {
		return say(stated, "a case is not handled: %s", brief(left[1]))
	}
	if need := needed.FindAllStringSubmatch(d.Text, -1); d.Code == 2322 && need != nil && strings.HasSuffix(d.Text, "type 'Main'.") {
		var out []message
		for _, service := range need {
			out = append(out, message{stated, fmt.Sprintf("the service `%s` is used and nothing provides it; `provide` it before `main`", service[1])})
		}
		return out
	}
	for _, text := range why {
		if rule := ruleInType.FindStringSubmatch(text); rule != nil {
			rule[1] = strings.ReplaceAll(rule[1], `\"`, `"`) // it was printed as a string literal
			if strings.Contains(text, "SqlError<") {
				return say(stated, "in this SQL: %s", rule[1])
			}
			return say(stated, "%s", rule[1])
		}
	}
	var q []string
	for _, m := range quoted.FindAllStringSubmatch(d.Text, -1) {
		q = append(q, m[1])
	}
	arg := func(i int) string {
		if i < len(q) {
			return q[i]
		}
		return "?"
	}
	written := p.from(d.Pos)
	switch d.Code {
	case 2304, 2552, 2580, 2581, 2582, 2583, 2584, 2591, 2592, 2593:
		name := arg(0)
		if instead, ok := javascript[name]; ok {
			return say(plainly, "`%s` does not exist; %s", name, instead)
		}
		if from := libraryNames()[name]; from != "" {
			return say(stated, "`%s` is in a library; import it: `import { %s } from \"%s\"`", name, name, from)
		}
		if d.Code == 2552 {
			return say(plainly, "`%s` is not declared; did you mean `%s`?", name, arg(1))
		}
		return say(plainly, "`%s` is not declared. Nothing of JavaScript exists unless the library declares it", name)
	case 2693:
		return say(plainly, "`%s` is a type, not a value", arg(0))
	case 2322, 2345, 2375, 2379:
		return []message{mismatch(p, d, arg(0), arg(1))}
	case 2488: // a pattern `[a, b]` on what is not a tuple
		if before := fromUnits(p.source[:min(d.Pos, len(p.source))]); strings.HasSuffix(strings.TrimRight(before, " "), "yield*") {
			return say(plainly, "`yield*` takes a step: `yield* bind(value)` in `Do(monad, ...)`, or an effect in `Do(function* () { ... })`")
		}
		return say(plainly, "only a tuple is taken apart by position; use `view(list)` and `match` for a list")
	case 7053: // an index on what is not a tuple
		return say(plainly, "there is no index operator; use `.get(i)`")
	case 2339, 2550: // 2550 is tsc's advice to change a setting, which there is none of
		return say(plainly, "%s", missingProperty(arg(0), arg(1)))
	case 2741:
		property, wanted := arg(0), arg(2)
		switch {
		case property == "[stmBrand]":
			return say(plainly, "an `IO` effect cannot run inside a transaction: a transaction may be retried")
		case strings.HasPrefix(property, "["):
			return say(plainly, "a `%s` comes from the library; a record written by hand cannot stand in for it", brief(wanted))
		}
		return say(plainly, "the field `%s` is missing: `%s` needs it", property, brief(wanted))
	case 2739, 2740:
		if !strings.Contains(arg(0), "{") { // two named types: which fields differ says nothing
			return []message{mismatch(p, d, arg(0), arg(1))}
		}
		_, fields, _ := strings.Cut(d.Text, ": ")
		return say(plainly, "`%s` needs these fields too: %s", brief(arg(1)), strings.TrimSuffix(fields, "."))
	case 2353:
		return say(plainly, "`%s` has no field `%s`", brief(arg(1)), arg(0))
	case 2362, 2363:
		return say(plainly, "arithmetic works on two integers or two `number`s, and this side is neither")
	case 2684:
		if m := thisContext.FindStringSubmatch(d.Text); m != nil {
			return say(plainly, "this method is for a `%s`, and this is a `%s`", brief(m[2]), brief(m[1]))
		}
		return say(plainly, "this method is not one this value has")
	case 2365:
		of := "two integers, two `number`s or two `string`s"
		if arg(2) != "" {
			return say(plainly, "`%s` works on %s, not on `%s` and `%s`; a float is written with a point, `0.0`", arg(0), of, brief(arg(1)), brief(arg(2)))
		}
		return say(plainly, "arithmetic works on %s", of)
	case 2367:
		return say(plainly, "these two can never be equal: `%s` and `%s`", brief(arg(0)), brief(arg(1)))
	case 2749:
		return say(plainly, "`%s` is a value, not a type", arg(0))
	case 2349:
		return say(plainly, "this is not a function, so it cannot be called")
	case 2554, 2555:
		switch {
		case strings.HasPrefix(written, "derive"):
			return say(stated, "`derive` needs a type made of data only, without functions")
		case strings.HasPrefix(written, "counterexample"):
			return say(stated, "`counterexample` makes up only what a schema can read: records, unions, lists, options, `Between` ranges, checked newtypes and plain values")
		case strings.HasPrefix(written, "schema"):
			return say(stated, "a schema needs records, unions, lists, options, ranges and plain values only")
		case strings.HasPrefix(written, "filter"):
			return say(plainly, "a filter on an endless stream says how many items in a row it may reject: `filter(keep, 1000)`")
		}
		var want, got string
		if m := arity.FindStringSubmatch(d.Text); m != nil {
			want, got = m[1], m[2]
			return say(plainly, "wrong number of arguments: this takes %s, and %s were given", want, got)
		}
	case 2459:
		return say(plainly, "`%s` is private to `%s`: it is not exported", arg(1), strings.Trim(arg(0), `"`))
	case 2305, 2614:
		return say(plainly, "`%s` exports no `%s`", strings.Trim(arg(0), `"`), arg(1))
	case 2307, 2792:
		if strings.HasPrefix(arg(0), library_) {
			return say(plainly, "there is no library `%s`; there are %s", arg(0), libraryList())
		}
		return say(plainly, "there is no file `%s`; import your own files by relative path, such as \"./name\"", arg(0))
	case 1192:
		return say(plainly, "import by name: `import { name } from \"./file\"`")
	case 6133, 6196, 6192, 6198:
		if len(q) == 0 {
			return say(consequence, "nothing imported or taken apart here is used; remove it")
		}
		return say(consequence, "`%s` is declared and never used; remove it, or `ignore(...)` its value", arg(0))
	case 2300, 2451:
		return say(plainly, "`%s` is declared twice", arg(0))
	case 2448, 2454:
		return say(plainly, "`%s` is used before it is declared", arg(0))
	case 7005, 7006, 7031, 7034:
		return say(consequence, "the type of `%s` cannot be worked out; write it", arg(0))
	case 7023, 7024:
		return say(plainly, "`%s` refers to itself, so it needs a written result type", arg(0))
	case 18046:
		return say(consequence, "the type of `%s` cannot be worked out here; write it", arg(0))
	case 2589:
		return say(plainly, "the types here nest too deeply to be checked")
	case 2456:
		return say(plainly, "the type `%s` refers to itself with nothing in between", arg(0))
	case 2314:
		return say(plainly, "`%s` needs its type arguments", arg(0))
	case 2344:
		return say(plainly, "`%s` does not fit here: a `%s` is needed", brief(arg(0)), brief(arg(1)))
	case 2355, 2366:
		return say(plainly, "not every path of this function gives a value")
	}
	return say(plainly, "%s", d.Text)
}

var arity = regexp.MustCompile(`Expected (?:at least )?([\d-]+) arguments?, but got (\d+)`)

const writeSchema = "a schema is written from the type: `schema<T>()`"

const writeDo = "write `Do(function* () { ... })`: what its steps are says which kind of block it is"

// What people reach for out of habit.
var javascript = map[string]string{
	"console": "use `print(...)`", "refinement": "a checked type is a `newtype` with a check: `newtype<Int, \"Even\">(\"Even\", (n) => n % 2 === 0)`",
	"objectSchema": writeSchema, "listSchema": writeSchema, "optionalSchema": writeSchema, "textSchema": writeSchema, "intSchema": writeSchema,
	"boolSchema": writeSchema, "floatSchema": writeSchema, "secretSchema": writeSchema, "choose": "write `match(value).case(pattern, f) ... .end()`", "io": writeDo, "result": writeDo, "option": writeDo, "transaction": writeDo, "JSON": "a `schema<T>()` reads and writes JSON", "Math": "integers and numbers have their own methods",
	"Date": "use `now()`", "setTimeout": "use `sleep` or `timeout`", "setInterval": "use `sleep` in a recursive `IO`",
	"fetch": "use `get(url)` or `post(url, body)`", "process": "use `environment(name)` for variables",
	"require": "write `import { name } from \"./file\"`", "Promise": "an effect is an `IO`", "eval": "no code is made at run time",
	"Array": "use `list(...)` and `List<T>`", "Map": "use `dict(order)`", "Set": "use a `Dict` with `unit` values",
	"Error": "errors are your own values, in a `Result` or `fail`", "parseInt": "a string has `.parseInt()`",
	"parseFloat": "a string has `.parseFloat()`", "String": "use `.show()` or `text(...)`", "Number": "write the number itself",
	"int": "a whole number is written by itself: `1`, not `int(1)`", "nonZero": "write the number itself: `3`, not `nonZero(3)`",
	"natural": "write the number itself: `3`, not `natural(3)`", "positive": "write the number itself: `3`, not `positive(3)`",
	"byte": "write the number itself where a `Byte` is asked for", "int32": "write the number itself where an `Int32` is asked for",
	"uint32": "write the number itself where an `Integer<\"u32\">` is asked for", "uint64": "write the number itself where an `Integer<\"u64\">` is asked for",
	// what the language once had, and what says it now
	"pattern": "write a regular expression: `regex(\"(?<year>\\d{4})\")`", "Pattern": "a `regex(\"...\")` reads text; a template writes it",
	"Floats": writeLists, "Ints": writeLists, "floatsOf": writeLists, "intsOf": writeLists,
	"tabulate": writeRange, "tabulateInts": writeRange, "sum": "a list has `.sum()`",
	"matrix": writeGrid, "Matrix": writeGrid, "begin": "name each step in `Do(function* () { const a = yield* ...; })`",
	"Refined": "`Refined<Int, \"Name\">` is made by a checked `newtype`", "toInt": "a number has `.toInt()`, which gives an `Option`",
}

const writeLists = "a `List` is the array: it has `sum`, `minimum`, `maximum`, `sorted`, `zipWith` and `runningSum`, run by the same kernels"
const writeRange = "`range(0, n).map(f)` builds a list by position"
const writeGrid = "`gridOf(rows, columns, at)` makes a grid of floats with its shape in its type"

// brief writes a type the way a program would, and not at full length.
func brief(t string) string {
	t = notInferred.ReplaceAllString(t, "$1")
	t = typeNoise.Replace(kindMark.ReplaceAllString(printedPath.ReplaceAllString(t, ""), ""))
	if r := []rune(t); len(r) > 72 {
		t = string(r[:70]) + "…"
	}
	return t
}

var typeNoise = strings.NewReplacer("Int & { [nonZeroBrand]: true; } & { [naturalBrand]: true; }", "Positive",
	"Int & { [nonZeroBrand]: true; }", "NonZero", "Int & { [naturalBrand]: true; }", "Natural", `Integer<"i64">`, "Int", `Integer<"i32">`, "Int32", `Integer<"u8">`, "Byte",
	`NonZero<"i64">`, "NonZero", `Natural<"i64">`, "Natural", "readonly ", "", ", never, never>", ">", ", never, Effect>", ">")

// notInferred is the mark that keeps a step's pattern from deciding its type.
var notInferred = regexp.MustCompile(`NoInfer<((?:[^<>]|<[^<>]*>)*)>`)

// printedPath is how `tsc` writes a type another file declares: with the file's path.
var printedPath = regexp.MustCompile(`import\("[^"]*"\)\.`)

// kindMark is what keeps a program's kind from passing for another argument: types alone read it.
var kindMark = regexp.MustCompile(` & \{ (readonly )?\[atKind\]\?: \([^{}]*?; \}`)

// unit writes a quantity's dimension as `m·s^-1`, from the type tsc works it out as.
func unit(quantity string) string {
	powers := map[string]int{}
	var names []string
	var add func(string, int)
	add = func(t string, sign int) {
		args := typeArguments(t)
		switch {
		case strings.HasPrefix(t, "UnitTimes<") && len(args) == 2:
			add(args[0], sign)
			add(args[1], sign)
		case strings.HasPrefix(t, "UnitInverse<") && len(args) == 1:
			add(args[0], -sign)
		default:
			for _, m := range dimension.FindAllStringSubmatch(t, -1) {
				if _, seen := powers[m[1]]; !seen {
					names = append(names, m[1])
				}
				power, _ := strconv.Atoi(m[2])
				powers[m[1]] += sign * power
			}
		}
	}
	args := typeArguments(strings.ReplaceAll(quantity, "readonly ", ""))
	if len(args) != 1 {
		return brief(quantity)
	}
	add(args[0], 1)
	var out []string
	for _, n := range names {
		switch powers[n] {
		case 0:
		case 1:
			out = append(out, n)
		default:
			out = append(out, fmt.Sprintf("%s^%d", n, powers[n]))
		}
	}
	if len(out) == 0 {
		return "no unit"
	}
	return strings.Join(out, "·")
}

var dimension = regexp.MustCompile(`(\w+): (-?\d+)`)

// typeArguments splits `Name<A, B>` into its arguments.
func typeArguments(t string) (out []string) {
	_, inside, ok := strings.Cut(t, "<")
	if !ok || !strings.HasSuffix(inside, ">") {
		return nil
	}
	inside = strings.TrimSuffix(inside, ">")
	depth, start := 0, 0
	for i, c := range inside {
		switch {
		case strings.ContainsRune("<{([", c):
			depth++
		case strings.ContainsRune("})]", c) || c == '>' && (i == 0 || inside[i-1] != '='):
			depth--
		case c == ',' && depth == 0:
			out = append(out, strings.TrimSpace(inside[start:i]))
			start = i + 1
		}
	}
	return append(out, strings.TrimSpace(inside[start:]))
}

// written is the operator that says what these methods of other languages do.
var operatorFor = map[string]string{"add": "+", "sub": "-", "mul": "*", "div": "/", "rem": "%", "mod": "%",
	"eq": "===", "equals": "===", "lt": "<", "le": "<=", "gt": ">", "ge": ">="}

// missingProperty explains a method that does not exist, including ones the language removed on purpose.
func missingProperty(property, of string) string {
	head, _, _ := strings.Cut(of, "<")
	if isText := of == "string" || strings.HasPrefix(of, `"`); isText {
		hint := map[string]string{"includes": "write `.contains(part)`", "substring": "write `.slice(from, to)`", "charAt": "write `.slice(i, i + 1)`",
			"concat": "write `a + b`", "trimStart": "there is `.trim()`", "trimEnd": "there is `.trim()`"}[property]
		if hint == "" {
			hint = "text has `length`, `contains`, `startsWith`, `endsWith`, `indexOf`, `slice`, `split`, `replace`, `trim`, `toUpperCase`, `toLowerCase`, `parseInt` and `parseFloat`, and `+` joins it"
		}
		return fmt.Sprintf("text has no `.%s`: %s", property, hint)
	}
	if property == "bind" && head == "IO" {
		return "there is no `.bind`: name each step in `Do(function* () { const a = yield* ...; })`"
	}
	if property == "min" || property == "max" {
		if head == "List" {
			return fmt.Sprintf("a list has `.%simum()`, which gives an `Option`", property)
		}
	}
	if operator, ok := operatorFor[property]; ok && (slices.Contains(integers, of) || of == "Bytes" && property == "equals") {
		return fmt.Sprintf("there is no `.%s` here: write `a %s b`", property, operator)
	}
	switch {
	case of == "Untrusted":
		return "outside data has no fields until a schema has read it: `schema<T>().decode(input)`"
	case head == "List" && (property == "head" || property == "reduce"):
		return fmt.Sprintf("only a `NonEmptyList` has `%s`; `.nonEmpty()` checks and gives one", property)
	case head == "PathParams":
		return fmt.Sprintf("the route %s has no `:%s`", strings.Join(typeArguments(of), ""), property)
	case isUnion(of):
		return fmt.Sprintf("not every case of `%s` has `%s`; take it apart with `match` first", brief(of), property)
	}
	return fmt.Sprintf("`%s` has no `%s`", brief(of), property)
}

// isUnion reports a type that is a union itself, not one that merely holds a union inside.
func isUnion(of string) bool {
	depth := 0
	for i := 0; i < len(of); i++ {
		switch of[i] {
		case '<', '(', '{', '[':
			depth++
		case '>', ')', '}', ']':
			if of[i] != '>' || i == 0 || of[i-1] != '=' { // not the arrow of a function
				depth--
			}
		case '|':
			if depth == 0 {
				return true
			}
		}
	}
	return false
}

var missingArm = regexp.MustCompile(`Property '([^']+)' is missing`)
var wrongArm = regexp.MustCompile(`^Types of property '([^']+)' are incompatible`)
var neverProperty = regexp.MustCompile(`property '([^']+)' which is declared`)
var integers = []string{"Int", "Int32", "Byte", `Integer<"i8">`, `Integer<"i16">`, `Integer<"u16">`, `Integer<"u32">`, `Integer<"u64">`}

// tagsIn finds the tags of the record types a message names.
var tagsIn = regexp.MustCompile(`\{ (?:readonly )?tag: "(\w+)"`)

// insideTransaction is text that ends where a transaction's block begins.
var insideTransaction = regexp.MustCompile(`atomically\(\s*Do\(\s*$`)

// bareSubject is a `match` of a written-out pair.
var bareSubject = regexp.MustCompile(`match\(\[[^\n]*$`)

// thisContext reads the receiver a method has and the one it wants.
var thisContext = regexp.MustCompile(`context of type '(.+)' is not assignable to method's 'this' of type '(.+)'\.`)

// caseNames writes the library's case types as the types they are cases of.
var caseNames = strings.NewReplacer("SomeCase<", "Option<", "NoneCase<", "Option<", "OkCase<", "Result<", "ErrCase<", "Result<")

// nthCall is text that ends at the argument of `.nth`.
var nthCall = regexp.MustCompile(`\.nth(<[^<>]*>)?\($`)

// blockOfFields is an arrow body that was meant to be a record.
var blockOfFields = regexp.MustCompile(`=>\s*\{\s*[A-Za-z_$]\w*\s*:[^;{}]*$`)

// mismatch says why a value of one type cannot go where another is wanted.
func mismatch(p *program, d diagnostic, got, want string) message {
	say := func(format string, args ...any) message { return message{plainly, fmt.Sprintf(format, args...)} }
	g, w := brief(got), brief(want)
	if strings.Contains(w, "& [Printable, ") { // several arguments, one of them not printable
		return say("only text, numbers and booleans are printed as they are; write `show(x)` for other data")
	}
	// `print` asks this of its arguments as one tuple
	if strings.HasSuffix(w, "& [Printable]") {
		g, w = strings.TrimSuffix(strings.TrimPrefix(g, "["), "]"), "Printable"
	}
	gh, _, _ := strings.Cut(g, "<")
	wh, _, _ := strings.Cut(w, "<")
	ga, wa := typeArguments(g), typeArguments(w)
	switch {
	case strings.HasPrefix(want, "Arms<"):
		for _, text := range reasons(d) {
			if m := wrongArm.FindStringSubmatch(text); m != nil {
				return message{stated, fmt.Sprintf("the arm `%s` of this `match` does not fit: an arm is given the whole case, not one of its fields", m[1])}
			}
			if m := missingArm.FindStringSubmatch(text); m != nil {
				return message{stated, fmt.Sprintf("`match` has no arm for the case `%s`", m[1])}
			}
		}
		return say("`match` needs exactly one arm for each case")
	case strings.HasPrefix(g, "ResultOf<Arms<") || strings.HasPrefix(got, "ResultOf<Arms<"):
		return message{consequence, "the arms of this `match` do not give what is expected"}
	case want == "never":
		for _, r := range d.Related {
			if m := neverProperty.FindStringSubmatch(r.Text); m != nil {
				return message{stated, fmt.Sprintf("there is no case `%s` here; remove this arm", m[1])}
			}
		}
		if before := fromUnits(p.source[:min(d.Pos, len(p.source))]); nthCall.MatchString(strings.TrimSpace(before)) {
			return say("the index %s is not inside this vector", g)
		}
		return say("nothing can go here: this `%s` is not allowed", g)
	case wh == "Printable":
		return say("`%s` cannot be printed; %s", g, printable(gh))
	case w == "Main" && gh == "IO":
		if len(ga) > 1 && ga[1] == "unknown" {
			return say("the errors of `main` cannot be worked out: a `yield*` in it may name something that is not an `IO`")
		}
		if len(ga) > 1 && ga[1] != "never" {
			return say("`main` must handle every error, and `%s` can still happen; add `.recover(...)`", ga[1])
		}
		return say("`main` is an `IO<Unit>` using the built-in effects; this is `%s`", g)
	case gh == "IO" && wh == "STM":
		return say("an `IO` effect cannot run inside a transaction: a transaction may be retried")
	case gh == "IO" && wh == "IO":
		if len(ga) > 0 && len(wa) > 0 && ga[0] != wa[0] && wa[0] == "never" {
			return say("this `IO` gives a `%s`, but it stands for one that never gives a value; end that one with `.map(...)` first", ga[0])
		}
		if len(ga) > 0 && len(wa) > 0 && ga[0] != wa[0] {
			return say("this `IO` gives a `%s` where a `%s` is needed", ga[0], wa[0])
		}
		if len(ga) > 2 && len(wa) > 2 && ga[2] != wa[2] {
			return say("this has the effects `%s`, and only `%s` is allowed here", ga[2], wa[2])
		}
		if len(ga) > 1 && len(wa) > 1 && ga[1] != wa[1] {
			return say("this can fail with `%s`, and only `%s` is allowed here", ga[1], wa[1])
		}
	case gh == "IO":
		return say("this is an effect, not a value of type `%s`: return the `IO`, or name its result with `yield*` inside `Do`", w)
	case gh == wh && (gh == "Channel" || gh == "Ref" || gh == "Dict"):
		return say("a `%s` cannot be widened: `%s` is not `%s`, or something wider could be put in", gh, g, w)
	case gh == wh && (gh == "Ord" || gh == "Eq" || gh == "Show" || gh == "Service"):
		return say("`%s` cannot be used as `%s`: it was written for fewer values", g, w)
	case strings.HasPrefix(w, "NonZero"):
		return say("this may be zero: a `%s` is needed, not `%s`; check with `.nonZero()`, or write the kind on the constant: `const k: NonZero = 3`", w, g)
	case wh == "Refined" && len(wa) == 2:
		return message{stated, fmt.Sprintf("this has not been checked: a checked %s is needed, not a plain `%s`; the newtype's `parse` gives one", wa[1], g)}
	case wh == "Between" && gh == "Between":
		return say("`%s` does not fit in `%s`", g, w)
	case wh == "Between" && len(wa) == 2:
		return say("`%s` is not known to lie between %s and %s; check with `between<%s, %s>(n)`", g, wa[0], wa[1], wa[0], wa[1])
	case wh == "Quantity" && gh == "Quantity":
		return say("the units differ: `%s` where `%s` is needed", unit(got), unit(want))
	case wh == "Grid" && len(ga) == 2 && len(wa) == 2:
		return say("the grid shapes differ: %s×%s where %s×%s is needed", ga[0], ga[1], wa[0], wa[1])
	case wh == "Vec" && gh == "Vec" && len(ga) == 2 && len(wa) == 2:
		if ga[0] != wa[0] {
			return say("these two vectors hold different things: `%s` and `%s`", ga[0], wa[0])
		}
		if ga[1] == wa[1] {
			return say("these two vectors may have different lengths; `.sameLength(other)` checks")
		}
		return say("the vectors differ in length: %s where %s is needed", ga[1], wa[1])
	case gh == "Option" && len(ga) == 1 && slices.Contains(integers, ga[0]) && slices.Contains(integers, w):
		return say("this may not be a `%s`: handle the Option, or, if it is a conversion and the low bits are what is wanted, ask with `...Wrapping()`", w)
	case slices.Contains(integers, g) && slices.Contains(integers, w):
		return say("integers of different sizes do not mix: `%s` where `%s` is needed", g, w)
	case gh == "Apply" || wh == "Apply":
		return say("`%s` is not `%s`: inside a generic function the kind is not known", g, w)
	}
	// the innermost reason, when it is about something smaller than the whole
	detail := ""
	if inner := reasons(d); len(inner) > 1 {
		if m := quoted.FindAllStringSubmatch(inner[len(inner)-1], -1); len(m) == 2 && brief(m[0][1]) != g {
			detail = fmt.Sprintf(" (inside them, `%s` is not `%s`)", brief(m[0][1]), brief(m[1][1]))
		}
	}
	// `tsc` takes a constant of a union to be the case it was written as, and infers from that
	if strings.HasPrefix(g, `"`) && strings.HasPrefix(w, `"`) && !strings.Contains(w, "|") && slices.ContainsFunc(d.Related, func(r diagnostic) bool { return strings.Contains(r.Text, "property 'tag'") }) {
		return say("expected %s, but this is `%s`; where a constant made `tsc` take one case alone, name the union in the call, as in `list<E>(...)`", strings.ReplaceAll(w, `"`, "`"), strings.Trim(g, `"`))
	}
	// the cases of `Option` and `Result` are the library's own names for them
	return say("expected `%s`, but this is `%s`%s", w, g, caseNames.Replace(detail))
}

// printable says why a value of this type cannot go into a string, and what to write.
func printable(head string) string {
	switch head {
	case "Secret":
		return "a secret is shown only through `reveal(\"why\")`"
	case "Int", "Int32", "Byte", "Integer":
		return "use `.show()`"
	}
	return "`print` takes text, numbers and booleans"
}

var position = regexp.MustCompile(`^(?:([^\s:]+\.ts):)?(\d+):(\d+) `)

// withSource puts under a message the line it is about, with the column marked.
func withSource(file string, messages []string) []string {
	for i, m := range messages {
		at := position.FindStringSubmatch(m)
		if at == nil {
			continue
		}
		path := file
		if at[1] != "" && at[1] != filepath.Base(file) {
			path = filepath.Join(filepath.Dir(file), at[1])
		}
		src, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		lines := strings.Split(string(src), "\n")
		line, _ := strconv.Atoi(at[2])
		column, _ := strconv.Atoi(at[3])
		if line < 1 || line > len(lines) {
			continue
		}
		text := []rune(strings.ReplaceAll(lines[line-1], "\t", " "))
		from := max(0, min(column-1, len(text))-60)
		shown := string(text[from:min(len(text), from+100)])
		messages[i] = fmt.Sprintf("%s\n    %s\n    %s^", m, shown, strings.Repeat(" ", max(0, min(column-1, len(text))-from)))
	}
	return messages
}
