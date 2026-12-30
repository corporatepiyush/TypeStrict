package rt

import (
	"math"
	"strings"
	"testing"
)

func TestBuilderWriteFloatMatchesFloatText(t *testing.T) {
	vals := []float64{
		0, math.Copysign(0, -1), 1, -1, 42.5, -0.25,
		1e-7, -1e-7, 1e-6, 9.99999e-7, 1.5e-12, 1e-100,
		1e20, 1e21, -1.2345e22, 1e100, 3.141592653589793,
		math.NaN(), math.Inf(1), math.Inf(-1),
	}
	for _, v := range vals {
		var b Builder
		b.WriteFloat(v)
		got := b.String()
		want := FloatText(v)
		if got != want {
			t.Fatalf("WriteFloat(%v) = %q, want %q", v, got, want)
		}
	}
}

func TestReplaceSeqMatchesSequentialReplace(t *testing.T) {
	xmlEscape := NewReplaceSeq([]ReplacePair{
		{From: "&", To: "&amp;"},
		{From: "<", To: "&lt;"},
		{From: ">", To: "&gt;"},
		{From: "\"", To: "&quot;"},
	})
	if !xmlEscape.singleByte {
		t.Fatalf("expected xmlEscape to use singleByte fast path")
	}
	xmlUnescape := NewReplaceSeq([]ReplacePair{
		{From: "&lt;", To: "<"},
		{From: "&gt;", To: ">"},
		{From: "&quot;", To: "\""},
		{From: "&apos;", To: "'"},
		{From: "&amp;", To: "&"},
	})
	if !xmlUnescape.hasLead || xmlUnescape.lead != '&' {
		t.Fatalf("expected xmlUnescape to use shared '&' lead guard")
	}
	jsonUnquote := NewReplaceSeq([]ReplacePair{
		{From: `\n`, To: "\n"},
		{From: `\t`, To: "\t"},
		{From: `\"`, To: `"`},
		{From: `\\`, To: `\`},
	})
	if !jsonUnquote.hasLead || jsonUnquote.lead != '\\' {
		t.Fatalf("expected jsonUnquote to use shared '\\' lead guard")
	}

	samples := []string{
		"", "plain ascii", "café",
		`Volume 42 <of> "many" & more`,
		`&lt;tag attr=&quot;a&apos;b&quot;&gt;&amp;&lt;/tag&gt;`,
		`\\n\t\"\\`, // tricky overlapping backslash edge case: MUST match sequential ReplaceAll!
		`hello\nworld\t\"quoted\"\\end`,
	}
	for _, seq := range []*ReplaceSeq{xmlEscape, xmlUnescape, jsonUnquote} {
		for _, s := range samples {
			want := s
			for _, p := range seq.pairs {
				want = strings.ReplaceAll(want, p.From, p.To)
			}
			got := seq.Apply(s)
			if got != want {
				t.Fatalf("Apply(%q) = %q, want %q", s, got, want)
			}
			var b Builder
			seq.WriteTo(&b, s)
			if b.String() != want {
				t.Fatalf("WriteTo(%q) = %q, want %q", s, b.String(), want)
			}
		}
	}
}

func TestFastGrammarCombinators(t *testing.T) {
	L := NewLexer(
		[]rune{0, 32, 33, 44, 45, 58, 59, 91, 92, 93, 94, 97, 123, 124},
		[]int32{
			// state 0
			-1, 1, -1, 2, -1, 3, -1, 4, -1, 5, -1, 6, -1, -1,
			// state 1: space
			-1, 1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
			// state 2: comma
			-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
			// state 3: colon
			-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
			// state 4: open
			-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
			// state 5: close
			-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
			// state 6: word
			-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, 6, -1, -1,
		},
		[]int16{-1, 0, 1, 2, 3, 4, 5},
		[]string{"space", "comma", "colon", "open", "close", "word"},
		[]bool{true, false, false, false, false, false},
	)
	g := Enclosed(
		L.Token("open"),
		SepBy(
			TokenTextThenSkip(L, "word", "colon", func(k string) string { return k }).
				Then(Choice(TokenMapText(L, "word", func(v string) string { return v }), TokenConst(L, "open", "OPEN")),
					func(k, v string) string { return k + "=" + v }),
			L.Token("comma"),
		),
		L.Token("close"),
	)
	res := g.Parse("[ a : b , c : d ]")
	if res.IsErr {
		t.Fatalf("unexpected parse error: %+v", res.Err)
	}
	if len(res.Value.Items) != 2 || res.Value.Items[0] != "a=b" || res.Value.Items[1] != "c=d" {
		t.Fatalf("unexpected parsed value: %+v", res.Value.Items)
	}
	empty := g.Parse("[]")
	if empty.IsErr || len(empty.Value.Items) != 0 {
		t.Fatalf("unexpected empty parse: %+v", empty)
	}
	bad := g.Parse("[ a : ]")
	if !bad.IsErr {
		t.Fatalf("expected parse error for missing value")
	}
}

func TestPackGenerateRepeatBytesAndBuilderBytes(t *testing.T) {
	if got := PackBytes(ListOf[U8]()); !got.Equals(NoBytes) {
		t.Fatalf("empty PackBytes = %q, want empty", got.s)
	}
	packed := PackBytes(ListOf[U8](65, 66, 67))
	if packed.TextOr("") != "ABC" {
		t.Fatalf("PackBytes = %q, want ABC", packed.TextOr(""))
	}
	gen := GenerateBytes(4, func(i Int) U8 { return U8('a' + i) })
	if gen.TextOr("") != "abcd" {
		t.Fatalf("GenerateBytes = %q, want abcd", gen.TextOr(""))
	}
	if !GenerateBytes(0, func(i Int) U8 { return 1 }).Equals(NoBytes) || !GenerateBytes(-5, func(i Int) U8 { return 1 }).Equals(NoBytes) {
		t.Fatalf("GenerateBytes(<=0) must return NoBytes")
	}
	rep := RepeatBytes(ByteOf(0), 5)
	if rep.Length() != 5 || rep.ByteAt(0, -1) != 0 || rep.ByteAt(4, -1) != 0 {
		t.Fatalf("RepeatBytes(0, 5) failed: len=%d", rep.Length())
	}
	if !RepeatBytes(ByteOf(0), 0).Equals(NoBytes) || !RepeatBytes(ByteOf(0), -3).Equals(NoBytes) || !RepeatBytes(NoBytes, 5).Equals(NoBytes) {
		t.Fatalf("RepeatBytes edge cases failed")
	}
	var b Builder
	b.Grow(8)
	b.WriteBytes(Utf8("hi"))
	b.AddU8('!')
	if b.Len() != 3 || b.Bytes().TextOr("") != "hi!" {
		t.Fatalf("Builder bytes = %q (len=%d), want hi!", b.Bytes().TextOr(""), b.Len())
	}
}

func TestBuilderWriteBinaryMatchesBytesHelpers(t *testing.T) {
	var b Builder
	b.WriteInt16be(I16(-32768))
	b.WriteWord16be(U16(0xBEEF))
	b.WriteInt32be(I32(-123456789))
	b.WriteWord32be(U32(0xDEADBEEF))
	b.WriteRepeatByte(U8(0), -4)
	b.WriteRepeatByte(U8(0), 0)
	b.WriteRepeatByte(U8(0), 70)
	b.WriteRepeatByte(U8(0xAA), 67)

	want := JoinBytes(ListOf(
		Int16be(I16(-32768)),
		Word16be(U16(0xBEEF)),
		Int32be(I32(-123456789)),
		Word32be(U32(0xDEADBEEF)),
		RepeatBytes(ByteOf(U8(0)), 70),
		RepeatBytes(ByteOf(U8(0xAA)), 67),
	))
	if !b.Bytes().Equals(want) {
		t.Fatalf("Builder binary output mismatch: len=%d want len=%d", b.Len(), want.Length())
	}
}
