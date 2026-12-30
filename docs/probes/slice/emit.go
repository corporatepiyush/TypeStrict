// Emits Go for a very small subset of TypeScript. Anything else stops the compiler.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf16"
)

type emitter struct {
	*program
	out      strings.Builder
	variants map[int]string // checker type id of a union member -> Go struct name
	byTag    map[string]string
}

func (e *emitter) fail(n *node) {
	check(fmt.Errorf("unsupported syntax: kind %d at offset %d", n.kind, n.pos))
}

// start skips the leading white space that node positions include.
// Positions on the wire count UTF-16 code units, not bytes.
func (e *emitter) start(n *node) int {
	units := utf16.Encode([]rune(e.source))
	at := n.pos
	for at < len(units) && (units[at] == ' ' || units[at] == '\t' || units[at] == '\r' || units[at] == '\n') {
		at++
	}
	return at
}

// union turns a discriminated union into a sealed interface and one struct per member.
func (e *emitter) union(decl *node) {
	name := decl.find(kindIdentifier).text
	var members []tsType
	id := e.typeAt(e.start(decl.find(kindIdentifier))).ID
	check(json.Unmarshal(e.call("getTypesOfType", e.args(map[string]any{"objectId": id})), &members))
	fmt.Fprintf(&e.out, "type %s interface{ is%s() }\n\n", name, name)
	for _, m := range members {
		var props []struct {
			Name      string
			Reference any
		}
		check(json.Unmarshal(e.call("getPropertiesOfType", e.args(map[string]any{"type": m.ID})), &props))
		tag, fields := "", ""
		for _, p := range props {
			var t tsType
			check(json.Unmarshal(e.call("getTypeOfSymbol", e.args(map[string]any{"symbol": p.Reference})), &t))
			switch {
			case p.Name == "tag":
				tag, _ = t.Value.(string)
			case e.typeString(t.ID) == "number":
				fields += "\t" + p.Name + " float64\n"
			default:
				check(fmt.Errorf("unsupported field %s: %s", p.Name, e.typeString(t.ID)))
			}
		}
		if tag == "" {
			check(fmt.Errorf("%s: every member needs a literal `tag`", name))
		}
		goName := name + "_" + tag
		e.variants[m.ID], e.byTag[tag] = goName, goName
		fmt.Fprintf(&e.out, "type %s struct {\n%s}\n\nfunc (%s) is%s() {}\n\n", goName, fields, goName, name)
	}
}

func (e *emitter) function(decl *node) {
	name, arrow := decl.kids[0].text, decl.find(kindArrowFunction)
	param := arrow.find(kindParameter)
	body := arrow.kids[len(arrow.kids)-1]
	fmt.Fprintf(&e.out, "func %s(%s %s) float64 {\n", name, param.kids[0].text, param.find(kindTypeReference).find(kindIdentifier).text)
	for body.kind == kindParenthesizedExpression {
		body = body.kids[0]
	}
	if body.kind == kindConditionalExpression {
		fmt.Fprintf(&e.out, "if %s {\nreturn %s\n}\nreturn %s\n}\n\n", e.expr(body.kids[0]), e.expr(body.kids[2]), e.expr(body.kids[4]))
		return
	}
	fmt.Fprintf(&e.out, "return %s\n}\n\n", e.expr(body))
}

func (e *emitter) expr(n *node) string {
	switch n.kind {
	case kindNumericLiteral:
		return "float64(" + n.text + ")"
	case kindIdentifier:
		return n.text
	case kindParenthesizedExpression:
		return "(" + e.expr(n.kids[0]) + ")"
	case kindBinaryExpression:
		left, op, right := n.kids[0], n.kids[1], n.kids[2]
		switch op.kind {
		case kindAsterisk:
			return e.expr(left) + " * " + e.expr(right)
		case kindPlus:
			return e.expr(left) + " + " + e.expr(right)
		case kindEquals3: // only `x.tag === "literal"`
			if left.kind == kindPropertyAccess && left.kids[1].text == "tag" && right.kind == kindStringLiteral {
				return fmt.Sprintf("is[%s](%s)", e.byTag[right.text], e.expr(left.kids[0]))
			}
		}
	case kindPropertyAccess:
		// The checker's narrowed type at this exact position says which struct it is.
		object, field := n.kids[0], n.kids[1].text
		variant, ok := e.variants[e.typeAt(e.start(object)).ID]
		if !ok {
			check(fmt.Errorf("`.%s` on a value the checker has not narrowed", field))
		}
		return fmt.Sprintf("%s.(%s).%s", e.expr(object), variant, field)
	case kindCallExpression:
		callee, args := n.kids[0], []string{}
		for _, a := range n.kids[1:] {
			args = append(args, e.expr(a))
		}
		if callee.kind == kindPropertyAccess && callee.kids[0].text == "console" {
			return "fmt.Println(" + strings.Join(args, ", ") + ")"
		}
		return e.expr(callee) + "(" + strings.Join(args, ", ") + ")"
	case kindObjectLiteralExpression:
		tag, fields := "", []string{}
		for _, p := range n.kids {
			if key, val := p.kids[0].text, p.kids[1]; key == "tag" {
				tag = val.text
			} else {
				fields = append(fields, key+": "+e.expr(val))
			}
		}
		return e.byTag[tag] + "{" + strings.Join(fields, ", ") + "}"
	}
	e.fail(n)
	return ""
}

func (e *emitter) file(root *node) string {
	e.out.WriteString("// Code generated from sample/main.ts. DO NOT EDIT.\npackage main\n\nimport \"fmt\"\n\n" +
		"func is[T any](v any) bool { _, ok := v.(T); return ok }\n\n")
	var main []string
	for _, s := range root.kids {
		switch s.kind {
		case kindTypeAlias:
			e.union(s)
		case kindVariableStatement:
			e.function(s.find(kindVariableDeclaration))
		case kindExpressionStatement:
			main = append(main, e.expr(s.kids[0]))
		case 1: // end of file
		default:
			e.fail(s)
		}
	}
	e.out.WriteString("func main() {\n" + strings.Join(main, "\n") + "\n}\n")
	return e.out.String()
}
