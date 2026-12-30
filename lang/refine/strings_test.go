package refine

import (
	"strings"
	"testing"
)

func TestSinkBuildersAndReplaceChains(t *testing.T) {
	code, counts := refineSource(t, `
type Node interface {
	isU__Node()
	Tag__() string
}
type Node__text struct{ Text string }
func (Node__text) isU__Node() {}
func (Node__text) Tag__() string { return "text" }

type Node__elem struct {
	Name     string
	Children rt.List[Node]
}
func (Node__elem) isU__Node() {}
func (Node__elem) Tag__() string { return "elem" }

func quoted(ctx__ rt.Env, s string) string {
	if len(s) == 0 {
		return "\"\""
	}
	return "\"" + s + "\""
}

func render(ctx__ rt.Env, n Node) string {
	switch x := n.(type) {
	case Node__text:
		return rt.Replace(rt.Replace(x.Text, "&", "&amp;"), "<", "&lt;")
	case Node__elem:
		sep := ","
		var b rt.Builder
		{
			xs := x.Children
			for _, v := range xs.Items {
				var t1 string
				{
					t1 = quoted(ctx__, x.Name) + ":" + render(ctx__, v)
				}
				b.Join(sep, t1)
			}
		}
		inner := b.String()
		return "<" + x.Name + ">" + inner + "</" + x.Name + ">"
	default:
		rt.Unreachable()
		panic(0)
	}
}
`)
	if counts["replace-chains"] == 0 {
		t.Fatalf("expected replace-chains to collapse nested rt.Replace, counts=%v\n%s", counts, code)
	}
	if counts["sink-builders"] == 0 {
		t.Fatalf("expected sink-builders to specialize render into render__into, counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "func render__into(b__ *rt.Builder") {
		t.Fatalf("expected render__into companion:\n%s", code)
	}
	if !strings.Contains(code, "func quoted__into(b__ *rt.Builder") {
		t.Fatalf("expected quoted__into helper companion:\n%s", code)
	}
	if !strings.Contains(code, ".WriteTo(") {
		t.Fatalf("expected ReplaceSeq.WriteTo inside render__into:\n%s", code)
	}
	// render__into must not allocate a nested rt.Builder inside the elem branch.
	intoIdx := strings.Index(code, "func render__into")
	if strings.Contains(code[intoIdx:], "var b rt.Builder") {
		t.Fatalf("expected nested rt.Builder eliminated inside render__into:\n%s", code[intoIdx:])
	}
}

func TestFastGrammarAndFastReadsAndMonadLowering(t *testing.T) {
	code, counts := refineSource(t, `
var L rt.Lexer

func makeGrammar(ctx__ rt.Env) rt.Grammar[string] {
	return rt.Choice(
		L.Token("text").Map(func(tok rt.Lexeme) string { return tok.Text }),
		L.Token("yes").Map(func(_ rt.Lexeme) string { return "true" }),
		L.Token("text").Then(L.Token("colon"), func(k rt.Lexeme, _ rt.Lexeme) string { return k.Text }),
	)
}

func emptyAndReads(b rt.Bytes, s string) string {
	if rt.Length(s) == rt.Int(0) {
		return rt.Text(float64(rt.ParseInt(s).OrElse(rt.Int(0))))
	}
	_ = rt.ParseFloat(s).Map(func(v float64) float64 { return v }).OrElse(float64(0))
	return b.Text().OrElse("")
}

func step(ctx__ rt.Env, xs rt.List[rt.Int], ok bool) rt.Result[rt.List[rt.Int]] {
	if !ok {
		return rt.Ok[rt.List[rt.Int]](xs)
	}
	return rt.Ok[rt.Int](rt.Int(7)).AndThen(func(v rt.Int) rt.Result[rt.List[rt.Int]] {
		return step(ctx__, xs.Append(v), false)
	})
}

func runStep(ctx__ rt.Env) rt.Result[rt.List[rt.Int]] {
	return step(ctx__, rt.ListOf[rt.Int](), true)
}
`)
	if counts["fast-grammar"] < 3 {
		t.Fatalf("expected fast-grammar rewrites, counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "rt.TokenMapText") || !strings.Contains(code, "rt.TokenConst") || !strings.Contains(code, "rt.TokenTextThenSkip") {
		t.Fatalf("expected fast grammar combinators:\n%s", code)
	}
	if !strings.Contains(code, "len(s) == 0") || !strings.Contains(code, "b.TextOr(\"\")") || !strings.Contains(code, "rt.ParseIntOr") || !strings.Contains(code, "rt.ParseFloatOr") || !strings.Contains(code, "rt.FloatText") {
		t.Fatalf("expected fastReads lowerings:\n%s", code)
	}
	// Inlining Result.AndThen in step() must remove the closure capture so xs.Append becomes AppendOwned!
	if !strings.Contains(code, "xs.AppendOwned(v)") {
		t.Fatalf("expected Result.AndThen inlining to unlock AppendOwned:\n%s", code)
	}
}
