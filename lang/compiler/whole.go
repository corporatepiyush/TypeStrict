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
	text := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(e.sourceOf(n), " ", ""), "_", ""))
	if text == "" {
		text = "0" // the zero that `-x` is taken from: nothing was written for it
	}
	id := e.typeOf(n).ID
	said := e.typeString(id)
	// a name may stand for a type with a condition: the conditions show once it is written out
	expanded := e.expanded(id)
	full := said + " " + expanded
	t := e.resolve(e.printed(id))
	negative := strings.HasPrefix(text, "-")

	// C9: inspect structured union members rather than unanchored `\bInt\b` regexes so
	// `Refined<Int, "Port"> | string` or `Abstract<Int, "Id"> | string` can never accept
	// an unchecked numeric literal!
	parts := e.members(e.typeOf(n))
	offers := false
	hasUnboundedInt := false
	var unionRanges [][2]string
	var literalNums []string
	if len(parts) > 1 {
		for _, m := range parts {
			ms, me := e.typeString(m.ID), e.expanded(m.ID)
			if isUnwrappedIntMember(ms, me) {
				offers = true
				msR := ranged.FindAllStringSubmatch(ms+" "+me, -1)
				if len(msR) == 0 {
					hasUnboundedInt = true
				} else {
					for _, rm := range msR {
						unionRanges = append(unionRanges, [2]string{rm[1], rm[2]})
					}
				}
			} else if numericLiteralRE.MatchString(strings.TrimSpace(ms)) {
				literalNums = append(literalNums, strings.TrimSpace(ms))
			}
		}
	}
	// `NoInfer<V>` hides the members of V: inspect top-level union arms of the alias.
	if m := hidden.FindStringSubmatch(said); m != nil {
		if body, ok := e.reg.aliases[m[1]]; ok && strings.Contains(body, "|") {
			for _, arm := range splitTopLevel(body, '|') {
				arm = strings.TrimSpace(arm)
				if isUnwrappedIntMember(arm, arm) {
					offers = true
					hasUnboundedInt = true
				}
			}
		}
	}
	if why := notANumber(said, expanded); why != "" && !offers && len(literalNums) == 0 {
		return e.fail(n, "%s", why)
	}
	// C9.5: if a union offers ONLY numeric literals (no general Int/number member), verify
	// the literal actually matches one of those numeric literal members.
	if len(parts) > 1 && !offers && len(literalNums) > 0 && !slices.Contains(strings.Split(said, " | "), "number") && !slices.Contains(strings.Split(said, " | "), "Showable") {
		if val, err := strconv.ParseInt(text, 0, 64); err == nil {
			matched := false
			for _, lit := range literalNums {
				if lv, lerr := strconv.ParseInt(lit, 0, 64); lerr == nil && lv == val {
					matched = true
					break
				}
			}
			if !matched {
				return e.fail(n, "%s is not one of `%s`", text, said)
			}
		}
	}
	kind := t.K
	// held as `any`, as `Int | string` is: a whole number among what is offered is one
	if kind != tInt && kind != tFloat && slices.ContainsFunc(strings.Split(expanded, " | "), func(part string) bool { return part == `Integer<"i64">` || part == "Int" }) {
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
	if kind == tAny || (offers || len(literalNums) > 0) && kind != tInt && kind != tFloat {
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
		case zero && nonZeroMarkerRE.MatchString(full):
			return e.fail(n, "zero is not allowed here")
		case negative && naturalMarkerRE.MatchString(full):
			return e.fail(n, "a natural number cannot be negative")
		}
		// C9.4: fail CLOSED if either bound overflows int64!
		checkRange := func(low, high string) (ok bool, badBounds bool) {
			value, vErr := strconv.ParseInt(text, 0, 64)
			from, errFrom := strconv.ParseInt(low, 10, 64)
			to, errTo := strconv.ParseInt(high, 10, 64)
			if vErr != nil || errFrom != nil || errTo != nil {
				return false, true
			}
			return value >= from && value <= to, false
		}
		if low, high, ok := strings.Cut(t.Range, ".."); ok {
			inRange, bad := checkRange(low, high)
			if bad {
				return e.fail(n, "range bounds %s to %s do not fit in `Int`", low, high)
			}
			if !inRange {
				return e.fail(n, "%s is outside %s to %s", text, low, high)
			}
		}
		// written out, a range shows wherever the type stands: `ref<Between<1, 10>>(n)` asks for
		// it inside an intersection, where the resolved type does not say the bounds.
		if t.Range == "" && !strings.Contains(full, " | ") {
			for _, m := range ranged.FindAllStringSubmatch(full, -1) {
				inRange, bad := checkRange(m[1], m[2])
				if bad {
					return e.fail(n, "range bounds %s to %s do not fit in `Int`", m[1], m[2])
				}
				if !inRange {
					return e.fail(n, "%s is outside %s to %s", text, m[1], m[2])
				}
			}
		}
		// C9.3: enforce Between bounds inside unions (e.g. `Between<1, 10> | string`) when no
		// unbounded Int member is present in the union!
		if t.Range == "" && !hasUnboundedInt && len(unionRanges) > 0 {
			satisfied := false
			for _, rg := range unionRanges {
				inRange, bad := checkRange(rg[0], rg[1])
				if bad {
					return e.fail(n, "range bounds %s to %s do not fit in `Int`", rg[0], rg[1])
				}
				if inRange {
					satisfied = true
					break
				}
			}
			if !satisfied {
				return e.fail(n, "%s is outside %s to %s", text, unionRanges[0][0], unionRanges[0][1])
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

var (
	numericLiteralRE = regexp.MustCompile(`^-?\d+$`)
	nonZeroMarkerRE  = regexp.MustCompile(`\b(nonZeroBrand|NonZero|Positive)\b`)
	naturalMarkerRE  = regexp.MustCompile(`\b(naturalBrand|Natural|Positive)\b`)
)

// isUnwrappedIntMember reports whether a single union member is a plain/ranged/marked
// integer type itself (NEVER `Refined<Int, ...>`, `Abstract<Int, ...>`, `Secret<Int>`,
// `Option<Int>`, or `{ a: Int }`) (`C9.1`).
func isUnwrappedIntMember(said, expanded string) bool {
	for _, form := range []string{said, expanded} {
		form = strings.TrimSpace(form)
		if form == "" {
			continue
		}
		if strings.Contains(form, "Refined<") || strings.Contains(form, "Abstract<") || strings.Contains(form, "Secret<") {
			return false
		}
	}
	// Check every `&` component of the expanded member is a plain integer/brand/range part.
	parts := splitTopLevel(strings.TrimSpace(expanded), '&')
	hasInt := false
	for _, p := range parts {
		p = strings.Trim(strings.TrimSpace(p), "()")
		if p == "Int" || strings.HasPrefix(p, "Integer<") {
			hasInt = true
			continue
		}
		if !plainNumber.MatchString(p) {
			return false
		}
	}
	return hasInt
}

// plainNumber matches the parts a literal's type may be made of: a size, what is known of the
// sign or range, and nothing anyone has to check or grant. (`C9.2`: `boolean` removed!)
var plainNumber = regexp.MustCompile(`^(-?\d+|Int|number|Integer<"[iu](8|16|32|64)">|InRange<-?\d+, -?\d+>|\{ readonly \[(naturalBrand|nonZeroBrand|finiteBrand)\]: true; \})$`)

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
	// a union that offers a genuine numeric member is satisfied by one: `1 | 2 | 3`, `Int | string`, `number | boolean`
	offered := strings.Split(full, " | ")
	if len(offered) > 1 && slices.ContainsFunc(offered, func(part string) bool {
		return plainNumber.MatchString(strings.Trim(strings.TrimSpace(part), "()"))
	}) {
		return ""
	}
	// Single-type or non-numeric union: require every intersection component to be numeric
	// (rejecting `string | boolean` cleanly under C9.2!).
	for alternative := range strings.SplitSeq(full, " | ") {
		for part := range strings.SplitSeq(alternative, " & ") {
			if !plainNumber.MatchString(strings.Trim(strings.TrimSpace(part), "()")) {
				return "a number cannot stand for `" + said + "`: build one the way that type is built"
			}
		}
	}
	return ""
}
