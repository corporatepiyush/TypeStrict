// `regex("(?<year>\\d{4})-(?<month>\\d\\d)")`. The literal is read while compiling: it must
// be a regular expression the engine can run in linear time, and its named groups are the
// fields of what `parse` gives. A group of digits is an `Int`, one that may take no part an
// `Option`. The compiler reads `regex` to the checker as `__regex<{ ... }>`.
package main

import (
	"fmt"
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"unicode"
)

// regexGroup is one named group, which becomes a field of the match.
type regexGroup struct {
	name     string
	cap      int
	number   bool
	optional bool
}

// readRegex lists the named groups of a pattern, or says what is wrong with it.
func readRegex(pattern string) (groups []regexGroup, wrong string) {
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return nil, strings.TrimPrefix(err.Error(), "error parsing regexp: ")
	}
	// The program also matches the pattern whole, between `\A(?:` and `)\z`, and an open
	// `\Q` would quote the closing half.
	if _, err := regexp.Compile(`\A(?:` + pattern + `)\z`); err != nil {
		return nil, "`\\Q` quotes up to `\\E`, which is missing"
	}
	var walk func(re *syntax.Regexp, optional, repeated bool)
	walk = func(re *syntax.Regexp, optional, repeated bool) {
		switch re.Op {
		case syntax.OpCapture:
			switch {
			case re.Name == "" || wrong != "":
			case !unicode.IsLetter(rune(re.Name[0])) || strings.Contains(re.Name, "__"):
				wrong = fmt.Sprintf("a group is named like a field: `%s` is not", re.Name)
			case slices.ContainsFunc(groups, func(g regexGroup) bool { return g.name == re.Name }):
				wrong = fmt.Sprintf("two groups are named `%s`", re.Name)
			case repeated:
				wrong = fmt.Sprintf("the group `%s` is inside a repetition, which would keep only its last turn; repeat inside the group, or match the items one at a time with `find` or a lexer", re.Name)
			default:
				groups = append(groups, regexGroup{re.Name, re.Cap, isNumber(re.Sub[0]), optional})
			}
		case syntax.OpStar:
			optional, repeated = true, true
		case syntax.OpPlus:
			repeated = true
		case syntax.OpQuest:
			optional = true
		case syntax.OpRepeat:
			optional, repeated = optional || re.Min == 0, repeated || re.Max != 1
		case syntax.OpAlternate:
			optional = true
		}
		for _, sub := range re.Sub {
			walk(sub, optional, repeated)
		}
	}
	walk(re, false, false)
	return groups, wrong
}

// isNumber reports a group that can only match a whole number written plainly.
func isNumber(re *syntax.Regexp) bool {
	digits := func(re *syntax.Regexp) bool {
		for re.Op == syntax.OpPlus || re.Op == syntax.OpRepeat && re.Min >= 1 {
			re = re.Sub[0]
		}
		return re.Op == syntax.OpCharClass && slices.Equal(re.Rune, []rune{'0', '9'})
	}
	// `\d\d\d` is a concatenation of digits
	all := func(parts []*syntax.Regexp) bool {
		return len(parts) > 0 && !slices.ContainsFunc(parts, func(p *syntax.Regexp) bool { return !digits(p) })
	}
	if re.Op != syntax.OpConcat {
		return digits(re)
	}
	if first := re.Sub[0]; first.Op == syntax.OpQuest && first.Sub[0].Op == syntax.OpLiteral && slices.Equal(first.Sub[0].Rune, []rune{'-'}) {
		return all(re.Sub[1:])
	}
	return all(re.Sub)
}

// regexType is the record type a pattern's groups give, so a wrong field name is a compile error.
func regexType(groups []regexGroup) string {
	var fields []string
	for _, g := range groups {
		t := "string"
		if g.number {
			t = "Int"
		}
		if g.optional {
			t = "Option<" + t + ">"
		}
		fields = append(fields, g.name+": "+t)
	}
	if len(fields) == 0 {
		return "{}"
	}
	return "{ " + strings.Join(fields, "; ") + " }"
}

// literalCalls lists the calls of one of the library's readers of literals: `name("...")`.
func literalCalls(root *node, name string) (out []*node) {
	var visit func(n *node)
	visit = func(n *node) {
		if n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == name && len(n.kids) == 2 &&
			(n.kids[1].kind == kString || n.kids[1].kind == kPlainText) {
			out = append(out, n)
		}
		for _, k := range n.kids {
			visit(k)
		}
	}
	visit(root)
	return out
}

// regex writes a pattern as a value of the package: it is compiled once, however often the
// function it stands in runs.
func (e *emitter) regex(n *node) (string, *Type) {
	t := e.checked(n)
	if t.K != tRegex || t.elem().K != tRecord && t.elem().K != tUnit {
		return e.fail(n, "write the pattern as a literal: regex(\"...\")")
	}
	pattern := callArgs(n)[0].text
	groups, wrong := readRegex(pattern)
	if wrong != "" {
		return e.fail(n, "%s", wrong)
	}
	record := t.elem()
	var body strings.Builder
	fmt.Fprintf(&body, "var r %s\n", record)
	for _, g := range groups {
		f := exported(g.name)
		from, to := 2*g.cap, 2*g.cap+1
		piece := fmt.Sprintf("text[at[%d]:at[%d]]", from, to)
		switch {
		case g.number && g.optional:
			fmt.Fprintf(&body, "if at[%d] >= 0 {\nv, ok := rt.Number(%s)\nif !ok {\nreturn r, false\n}\nr.%s = rt.Some(v)\n}\n", from, piece, f)
		case g.number:
			fmt.Fprintf(&body, "{\nv, ok := rt.Number(%s)\nif !ok {\nreturn r, false\n}\nr.%s = v\n}\n", piece, f)
		case g.optional:
			fmt.Fprintf(&body, "if at[%d] >= 0 {\nr.%s = rt.Some(%s)\n}\n", from, f, piece)
		default:
			fmt.Fprintf(&body, "r.%s = %s\n", f, piece)
		}
	}
	e.regexes++
	name := fmt.Sprintf("regex%d__", e.regexes)
	fmt.Fprintf(&e.decls, "var %s = rt.NewRegex(%q, func(text string, at []int) (%s, bool) {\n%sreturn r, true\n})\n\n", name, pattern, record, body.String())
	return name, t
}
