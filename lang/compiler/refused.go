package main

import (
	"fmt"
	"strings"
)

// What each refused piece of syntax is called, and what to write instead. A number is the
// TypeScript syntax kind.
var refused = map[int]string{}

// init gives each refused construct a message naming the language's replacement.
func init() {
	say := func(message string, kinds ...int) {
		for _, k := range kinds {
			refused[k] = message
		}
	}
	say("`bigint` literals do not exist; an integer is written `1`", 9, 162)
	say("regular expressions do not exist; use the string methods, or `regex(\"(?<name>\\\\w+)\")`", 13)
	say("`...` rest does not exist; take a `List<T>`", 25)
	say("the comma operator does not exist; write one expression, or two steps in a do-block", 27)
	say("`?.` does not exist: there is nothing to be undefined; `match` on the Option", 28)
	say("`==` does not exist; use `===`", 34)
	say("`!=` does not exist; use `!==`", 35)
	say("`**` does not exist; multiply, or `fold` over a `range`", 42)
	say("`%` is for integers, with a divisor that cannot be zero; a float has no remainder, so write `a - (a / b).trunc() * b`", 44)
	say("`++` and `--` do not exist: values never change; write `n + 1` and name the result", 45, 46, 226)
	say("shift operators do not exist", 47, 48, 49)
	say("bit operators do not exist", 50, 51, 52)
	say("decorators do not exist", 59, 171)
	say("`??` does not exist: nothing is null or undefined; use the Option's `orElse`", 60)
	say("assignment does not exist: values never change; name a new `const`", 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77)
	say("`default` does not exist; write `export const name = ...` and import it by name", 89, 278)
	say("`import(...)` does not exist; import at the top of the file", 101)
	say("`in` does not exist: a value's fields are fixed by its type", 102)
	say("`instanceof` does not exist; use `match` on a union with a `tag`", 103)
	say("`new` does not exist; call the function that makes the value, such as `list(...)`", 104, 215)
	say("`null` does not exist; use Option", 105)
	say("`super` does not exist: there are no classes", 107)
	say("`this` does not exist; pass the value as a parameter", 109, 198)
	say("`void` does not exist; a function with nothing to say returns `Unit`", 115)
	say("`any` does not exist; write the type, or a type parameter", 132)
	say("`async` does not exist; an effect is an `IO`: write `Do(function* () { ... })`", 133)
	say("`await` does not exist; inside a do-block write `const x = yield* e`", 134, 224)
	say("`declare` is reserved for the prelude: a value must be written, not assumed", 137)
	say("`object` does not exist; write the record type", 150)
	say("`symbol` does not exist", 154)
	say("`undefined` does not exist; use Option", 156)
	say("`unknown` does not exist; data from outside is `Untrusted` and is read by a schema", 158)
	say("a field name is written out; keys worked out at run time belong in a `dict`", 168)
	say("a type cannot have a method: write a field holding a function, `readonly f: (x: Int) => Int`", 174)
	say("methods do not exist: write a field holding a function, `f: (x) => ...`", 175)
	say("classes do not exist; use a record type and functions", 173, 176, 177, 186, 232, 264)
	say("getters and setters do not exist; write a field, or a function", 178, 179)
	say("call signatures do not exist; write a function type, `(x: Int) => Int`", 180, 181)
	say("index signatures do not exist; use `Dict<K, V>`", 182)
	say("type predicates and `asserts` do not exist, since nothing would check them; return an `Option`, or make a checked `newtype`", 183)
	say("a tuple cannot have optional or rest elements", 191, 192)
	say("tuple labels do not exist; use a record", 203)
	say("there are no array literals; use `list(...)`", 210)
	say("there is no index operator; use `.get(i)`", 213)
	say("tagged templates do not exist; call the function", 216)
	say("type assertions do not exist: `tsc` must be able to check the type as written", 217)
	say("`delete` does not exist: values never change; build a record without the field", 221)
	say("`typeof` on a value does not exist: the type is known; use `match` on a union with a `tag`", 222)
	say("`void e` does not exist; to drop a value write `ignore(e)`", 223)
	say("`...` in a call does not exist; join lists with `.concat(other)`", 231)
	say("`as` does not exist: it would overrule the checker", 235)
	say("`!` assertions do not exist; `match` on the Option", 236)
	say("`import.meta` does not exist", 237)
	say("`satisfies` does not exist; annotate the constant instead", 239)
	say("a `;` on its own does nothing; remove it", 243)
	say("`if` does not exist; write `condition ? a : b`, or `match`", 246)
	say("loops do not exist; use `map`, `filter`, `fold`, `forEach` or recursion", 247, 248, 249, 250, 251, 252, 253)
	say("`with` does not exist", 255)
	say("`switch` does not exist; use `match` on a union with a `tag`, or `match(value).case(...)`", 256)
	say("labels do not exist", 257)
	say("`throw` does not exist; return a `Result`, or `fail(error)` inside an `IO`", 258)
	say("`try` does not exist; errors are values: use `.recover(...)`, or `match` the `Result`", 259)
	say("`debugger` does not exist; print the value", 260)
	say("use `const name = (...) => ...`", 263)
	say("`interface` only declares a kind: "+kindExample+"; a type is `type Name = { ... }`", kInterface)
	say("`enum` does not exist; write a union: `type Color = { readonly tag: \"red\" } | { readonly tag: \"green\" }`", 267)
	say("namespaces do not exist; a file is a module", 268, 269, 271)
	say("write `import { name } from \"./file\"`", 272, 284)
	say("write `export` before the declaration itself", 279, 280, 281, 282)
}

// unknownSyntax covers whatever the table does not name: the code itself is quoted.
func unknownSyntax(source string) string {
	line, _, _ := strings.Cut(source, "\n")
	if len(line) > 40 {
		line = line[:40] + "…"
	}
	return fmt.Sprintf("`%s` is not part of the language", line)
}
