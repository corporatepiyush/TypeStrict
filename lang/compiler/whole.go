// A whole number written plainly. The checker has inferred, from the place it stands in, what
// kind of number that place asks for; what it cannot check about the value is checked here.
package main

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// checkLiterals judges the literals nothing was written for, such as those of a generic
// function no one calls: each must still be a number its place can take.
func (e *emitter) checkLiterals(n *node) {
	if n.kind == kWhole && !e.judged[n] {
		e.whole(n)
	}
	for _, k := range n.kids {
		e.checkLiterals(k)
	}
}

// whole gives the Go for a literal and its type.
func (e *emitter) whole(n *node) (string, *Type) {
	e.judged[n] = true
	text := strings.ReplaceAll(strings.ReplaceAll(e.sourceOf(n), " ", ""), "_", "")
	if text == "" {
		text = "0" // the zero that `-x` is taken from: nothing was written for it
	}
	id := e.typeOf(n).ID
	said := e.typeString(id)
	// a name may stand for a type with a condition: the conditions show once it is written out
	full := said + " " + e.expanded(id)
	t := e.resolve(e.printed(id))
	negative := strings.HasPrefix(text, "-")
	// The checker gives a literal whatever type its place asks for, so a place that asks for a
	// checked value, or states a rule, would be satisfied by saying so. Only numbers may be.
	// a union that has an integer among its members takes one, under whatever name it goes
	offers := false
	if parts := e.members(e.typeOf(n)); len(parts) > 1 {
		offers = slices.ContainsFunc(parts, func(m tsType) bool { return offersInt.MatchString(e.typeString(m.ID) + " " + e.expanded(m.ID)) })
	}
	// `NoInfer<V>` hides the members of V: what the alias was written as says them
	if m := hidden.FindStringSubmatch(said); m != nil {
		offers = offers || offersInt.MatchString(e.reg.aliases[m[1]]) && strings.Contains(e.reg.aliases[m[1]], "|")
	}
	if why := notANumber(said, e.expanded(id)); why != "" && !offers {
		return e.fail(n, "%s", why)
	}
	kind := t.K
	// held as `any`, as `Int | string` is: a whole number among what is offered is one
	if kind != tInt && kind != tFloat && slices.ContainsFunc(strings.Split(e.expanded(id), " | "), func(part string) bool { return part == `Integer<"i64">` || part == "Int" }) {
		kind, t = tInt, intType
	}
	// what may be printed takes an integer as readily as a float: the number is as written
	if kind != tInt && slices.Contains(strings.Split(said, " | "), "Showable") {
		kind, t = tInt, intType
	}
	// `number | boolean`, what `text` takes: of the two, a number is what was written
	if kind != tInt && slices.Contains(strings.Split(said, " | "), "number") {
		kind, t = tFloat, simple(tFloat)
	}
	// a union of unlike literals, `1 | "a"`, is held as `any`: the number is as it was written
	if kind == tAny || offers && kind != tInt && kind != tFloat {
		if strings.Contains(text, ".") {
			kind, t = tFloat, simple(tFloat)
		} else {
			kind, t = tInt, intType
		}
	}
	switch kind {
	case tFloat:
		if value, err := strconv.ParseInt(text, 0, 64); err == nil {
			return "float64(" + strconv.FormatInt(value, 10) + ")", t
		}
		return e.fail(n, "%s is too large to write without a decimal point", text)
	case tInt:
		bits := map[string]int{"I8": 8, "I16": 16, "I32": 32, "U8": 8, "U16": 16, "U32": 32, "U64": 64, "Int": 64, "": 64}[t.Name]
		unsigned := strings.HasPrefix(t.Name, "U")
		var err error
		zero := false
		if unsigned {
			var value uint64
			value, err = strconv.ParseUint(strings.TrimPrefix(text, "-"), 0, bits)
			zero = err == nil && value == 0
		} else {
			var value int64
			value, err = strconv.ParseInt(text, 0, bits)
			zero = err == nil && value == 0
		}
		name := said
		if t.Name == "Int" || t.Name == "" {
			name = "Int"
		}
		switch {
		case negative && unsigned:
			return e.fail(n, "%s is negative, and `%s` has no negative numbers", text, name)
		case err != nil:
			return e.fail(n, "%s does not fit in `%s`", text, name)
		case zero && (strings.Contains(full, "nonZeroBrand") || strings.Contains(full, "NonZero") || strings.Contains(full, "Positive")):
			return e.fail(n, "zero is not allowed here")
		case negative && (strings.Contains(full, "naturalBrand") || strings.Contains(full, "Natural") || strings.Contains(full, "Positive")):
			return e.fail(n, "a natural number cannot be negative")
		}
		if low, high, ok := strings.Cut(t.Range, ".."); ok {
			value, _ := strconv.ParseInt(text, 0, 64)
			from, errFrom := strconv.ParseInt(low, 10, 64)
			to, errTo := strconv.ParseInt(high, 10, 64)
			if errFrom == nil && errTo == nil && (value < from || value > to) {
				return e.fail(n, "%s is outside %s to %s", text, low, high)
			}
		}
		// written out, a range shows wherever the type stands: `ref<Between<1, 10>>(n)` asks for
		// it inside an intersection, where the resolved type does not say the bounds
		if t.Range == "" && !strings.Contains(full, " | ") {
			value, _ := strconv.ParseInt(text, 0, 64)
			for _, m := range ranged.FindAllStringSubmatch(full, -1) {
				from, errFrom := strconv.ParseInt(m[1], 10, 64)
				to, errTo := strconv.ParseInt(m[2], 10, 64)
				if errFrom == nil && errTo == nil && (value < from || value > to) {
					return e.fail(n, "%s is outside %s to %s", text, m[1], m[2])
				}
			}
		}
		goName := t.Name
		if goName == "" {
			goName = "Int"
		}
		return "rt." + goName + "(" + text + ")", t
	case tUnknown, tParam:
		return e.fail(n, "cannot tell what kind of number %s is here; annotate the place it stands in", text)
	}
	return e.fail(n, "a number where `%s` is needed", said)
}

// plainNumber matches the parts a literal's type may be made of: a size, what is known of the
// sign or range, and nothing anyone has to check or grant.
var plainNumber = regexp.MustCompile(`^(-?\d+|Int|number|boolean|Integer<"[iu](8|16|32|64)">|InRange<-?\d+, -?\d+>|\{ readonly \[(naturalBrand|nonZeroBrand|finiteBrand)\]: true; \})$`)

var inferredElsewhere = regexp.MustCompile(`NoInfer<(Int|Integer<"[iu](?:8|16|32|64)">)>`)

// ranged finds the bounds of a range in a written-out type.
var ranged = regexp.MustCompile(`InRange<(-?\d+), (-?\d+)>`)

var hidden = regexp.MustCompile(`^NoInfer<(\w+)>$`)

var refinedName = regexp.MustCompile(`Refined<.*?, "([^"]*)">`)

// notANumber says why a literal may not have this type, or nothing if it may.
func notANumber(said, full string) string {
	if m := ruleInType.FindStringSubmatch(full); m != nil {
		return m[1]
	}
	if m := refinedName.FindStringSubmatch(full); m != nil {
		return "this has not been checked: a checked \"" + m[1] + "\" is needed, not a plain `Int`; the newtype's `parse` gives one"
	}
	// `NoInfer<Int>` says where the type is not to be worked out from: it is still `Int`
	full = inferredElsewhere.ReplaceAllString(full, "$1")
	// a union that offers a number is satisfied by one: `1 | 2 | 3`, `Int | string`
	offered := strings.Split(full, " | ")
	if len(offered) > 1 && slices.ContainsFunc(offered, func(part string) bool { return plainNumber.MatchString(strings.Trim(part, "()")) }) {
		return ""
	}
	for alternative := range strings.SplitSeq(full, " | ") {
		for part := range strings.SplitSeq(alternative, " & ") {
			if !plainNumber.MatchString(strings.Trim(part, "()")) {
				// `number | boolean` is what `text` takes, and `string` is judged by the rules below
				if part == "string" || part == "boolean" {
					continue
				}
				return "a number cannot stand for `" + said + "`: build one the way that type is built"
			}
		}
	}
	return ""
}
