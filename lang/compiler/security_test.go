package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyGeneratedGo(t *testing.T) {
	good := []byte(`package main

import (
	"lang/rt"
	"runtime/debug"
	"strings"
)

var _ = strings.TrimSpace
var _ = debug.SetMaxStack
var _ rt.Int

func main() {}
`)
	if err := verifyGeneratedGo(good); err != nil {
		t.Fatalf("expected valid generated Go to pass gate, got: %v", err)
	}

	cases := []struct {
		name string
		code string
	}{
		{"disallowed_import", "package main\nimport \"os/exec\"\nvar _ = exec.Command\nfunc main() {}\n"},
		{"unsafe_import", "package main\nimport \"unsafe\"\nvar _ = unsafe.Pointer(nil)\nfunc main() {}\n"},
		{"go_linkname", "package main\n//go:linkname evil runtime.nanotime\nfunc evil() int64\nfunc main() {}\n"},
		{"go_embed", "package main\n//go:embed /etc/passwd\nvar s string\nfunc main() {}\n"},
		{"go_noinline_in_user", "package main\n//go:noinline\nfunc f() {}\nfunc main() {}\n"},
		{"func_init", "package main\nfunc init() {}\nfunc main() {}\n"},
		{"syntax_error", "package main\nfunc main( {\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := verifyGeneratedGo([]byte(tc.code)); err == nil {
				t.Fatalf("expected verifyGeneratedGo to reject %s, but it passed", tc.name)
			}
		})
	}
}

func TestStripTSComments(t *testing.T) {
	src := "const a = \"/* keep */ // keep\";\nconst b = `hello /* keep */ ${1 /* drop */ + 2} // keep`; // drop line\nconst c = '/* keep */'; /* drop block */ const d = 3;"
	got := stripTSComments(src)
	for _, want := range []string{`"/* keep */ // keep"`, "`hello /* keep */ ${1   + 2} // keep`", `'/* keep */'`, `const d = 3;`} {
		if !strings.Contains(got, want) {
			t.Fatalf("stripTSComments lost %q in %q", want, got)
		}
	}
	for _, banned := range []string{"drop line", "drop block", "/* drop */"} {
		if strings.Contains(got, banned) {
			t.Fatalf("stripTSComments kept comment %q in %q", banned, got)
		}
	}
}

func TestScanTSCommentDirectives(t *testing.T) {
	bad := []string{
		"// @ts-ignore\nconst x = 1;",
		"/* @ts-expect-error */\nconst x = 1;",
		"/*\n * @ts-nocheck\n */\nconst x = 1;",
		"///<reference path=\"evil.d.ts\"/>\nconst x = 1;",
		"///   <reference types=\"node\" />\nconst x = 1;",
		"///<amd-module name=\"x\"/>\nconst x = 1;",
	}
	for _, src := range bad {
		if errs := scanTSCommentDirectives(src); len(errs) == 0 {
			t.Fatalf("expected directive error for %q", src)
		}
	}

	good := []string{
		`const s = "// @ts-ignore";`,
		`const s = '///<reference path="x"/>';`,
		"const s = `/* @ts-nocheck */ ${1} // @ts-expect-error`;",
		"// normal comment about types\nconst x = 1;",
	}
	for _, src := range good {
		if errs := scanTSCommentDirectives(src); len(errs) > 0 {
			t.Fatalf("unexpected directive error for %q: %v", src, errs)
		}
	}
}

func TestScanUserInternalNames(t *testing.T) {
	for _, bad := range []string{
		"const x = __c(1);",
		`const r = __regex("abc");`,
		"const n = __n(5);",
		"const f = __io(function*() { return 1; });",
		"const s = __same(1, 2);",
	} {
		if errs := scanUserInternalNames(bad); len(errs) == 0 {
			t.Fatalf("expected internal name error for %q", bad)
		}
	}
	for _, good := range []string{
		`const s = "__c(1) __regex";`,
		"// __c(1)\nconst x = 1;",
		"const m1__helper = 1;",
		"const normal_name = 2;",
	} {
		if errs := scanUserInternalNames(good); len(errs) > 0 {
			t.Fatalf("unexpected internal name error for %q: %v", good, errs)
		}
	}
}

func TestReplaceSentinelsPreservesLiterals(t *testing.T) {
	code := "s := \"§zero§ §err§ §none§ §sep§\"\nr := `§zero§`\n// §zero§\nreturn §zero§, err\nreturn §err§(e)\nreturn §none§\nb.Join(§sep§, \"§sep§\")\n"
	got := replaceSentinels(code, map[string]string{
		"§zero§": "*new(string)",
		"§err§":  "rt.Err[string]",
		"§none§": "rt.None[string]()",
		"§sep§":  "sep1",
	})
	for _, want := range []string{
		`s := "§zero§ §err§ §none§ §sep§"`,
		"r := `§zero§`",
		"// §zero§",
		"return *new(string), err",
		"return rt.Err[string](e)",
		"return rt.None[string]()",
		`b.Join(sep1, "§sep§")`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("replaceSentinels missing %q in:\n%s", want, got)
		}
	}
}

func TestSanitizeDirectivePreventsBreakout(t *testing.T) {
	// C1 & C4: malicious newlines inside union tags or filenames must never emit extra lines.
	code := "package main\n\nfunc main() {}\n"
	injected := annotate([]byte(code), facts{
		whole: []string{"contract 1", "evil\n//go:linkname pwn runtime.nanotime"},
		names: map[string][]string{"main": {"case U a\nfunc init() {}"}},
	}, map[string]string{"main": "evil\n//go:embed /etc/passwd\nfile.ts:1"})
	if err := verifyGeneratedGo(injected); err != nil {
		t.Fatalf("sanitized annotate output failed security gate: %v\n%s", err, injected)
	}
}

func TestExportedAndStructTagSafety(t *testing.T) {
	tricky := []string{
		"content-type",
		"a` int\nfunc init() {} //`",
		"123field",
		"a b\tc\nd",
		`"quoted"`,
	}
	for _, key := range tricky {
		fieldName := exported(key)
		tag := structTag(key)
		src := "package main\ntype T struct {\n\t" + fieldName + " string " + tag + "\n}\n"
		if _, err := parser.ParseFile(token.NewFileSet(), "t.go", src, parser.ParseComments); err != nil {
			t.Fatalf("exported(%q)=%q tag=%s produced invalid Go: %v\n%s", key, fieldName, tag, err, src)
		}
		if err := verifyGeneratedGo([]byte(src)); err != nil {
			t.Fatalf("exported(%q) tripped security gate: %v\n%s", key, err, src)
		}
	}
}

func TestValidRouteParamAndNumericPattern(t *testing.T) {
	for _, ok := range []string{"id", "user_id", "item2"} {
		if !validRouteParam(ok) {
			t.Fatalf("expected valid route param %q", ok)
		}
	}
	for _, bad := range []string{"", "1abc", "a int", "a\nb", "a__b", "a-b"} {
		if validRouteParam(bad) {
			t.Fatalf("expected invalid route param %q", bad)
		}
	}
	for _, ok := range []string{"0", "42", "-42", "3.14", "-1e-5", "0xff", "-0b101"} {
		if !isNumericPattern(ok) {
			t.Fatalf("expected valid numeric pattern %q", ok)
		}
	}
	for _, bad := range []string{"!true", "-x", "1 + 2", "func(){}()", ""} {
		if isNumericPattern(bad) {
			t.Fatalf("expected invalid numeric pattern %q", bad)
		}
	}
}

func TestSecurityEndToEnd(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	writeTS := func(name, src string) string {
		dir := t.TempDir()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}

	// C1: Newline + //go:linkname + func init() inside a union tag compiles cleanly and passes gate even with OPT=none.
	t.Run("C1_union_tag_newline", func(t *testing.T) {
		p := writeTS("c1.ts", `
type U = { readonly tag: "ok\n//go:linkname x y\nfunc init(){}" } | { readonly tag: "b" };
const makeU = (k: boolean): U => k ? { tag: "ok\n//go:linkname x y\nfunc init(){}" } : { tag: "b" };
export const main: IO<Unit, never, "console"> = Do(function* () {
	const u = makeU(false);
	yield* print(u.tag);
	return unit;
});
`)
		code, errs := compile(root, p, false, optimisations("none"))
		if len(errs) > 0 {
			t.Fatalf("expected C1 sanitized union to compile safely, got: %v", errs)
		}
		if err := verifyGeneratedGo(code); err != nil {
			t.Fatalf("C1 generated Go failed gate: %v", err)
		}
		if strings.Contains(string(code), "\n//go:linkname") || strings.Contains(string(code), "\nfunc init()") {
			t.Fatalf("C1 breakout occurred in generated Go:\n%s", code)
		}
	})

	// C2: Quoted record field with backtick + newline compiles safely without Go code injection.
	t.Run("C2_quoted_field_tag", func(t *testing.T) {
		p := writeTS("c2.ts", `
type Headers = { readonly "content-type": string; readonly "x`+"`"+`y": string };
export const main: IO<Unit, never, "console"> = Do(function* () {
	const h: Headers = { "content-type": "text/plain", "x`+"`"+`y": "ok" };
	yield* print(show(h));
	return unit;
});
`)
		code, errs := compile(root, p, false, optimisations("none"))
		if len(errs) > 0 {
			t.Fatalf("expected C2 quoted field to compile safely, got: %v", errs)
		}
		if err := verifyGeneratedGo(code); err != nil {
			t.Fatalf("C2 generated Go failed gate: %v", err)
		}
	})

	// C3: match().case() allows negative numeric literals but rejects arbitrary unary expressions.
	t.Run("C3_choose_prefix_unary", func(t *testing.T) {
		good := writeTS("c3good.ts", `
const classify = (x: Int): string =>
	match(x)
		.case(-1, (_) => "neg")
		.else((_) => "other");
export const main: IO<Unit, never, "console"> = print(classify(-1));
`)
		if code, errs := compile(root, good, false, optimisations("none")); len(errs) > 0 {
			t.Fatalf("expected C3 negative literal pattern to compile, got: %v", errs)
		} else if err := verifyGeneratedGo(code); err != nil {
			t.Fatalf("C3 generated Go failed gate: %v", err)
		}
		bad := writeTS("c3bad.ts", `
const classify = (x: boolean): string =>
	match(x)
		.case(!true, (_) => "no")
		.else((_) => "yes");
export const main: IO<Unit, never, "console"> = print(classify(false));
`)
		if _, errs := compile(root, bad, false, optimisations("none")); len(errs) == 0 {
			t.Fatalf("expected C3 non-numeric prefix unary pattern to be rejected")
		}
	})

	// C4: Malicious route parameter must be rejected.
	t.Run("C4_route_param_injection", func(t *testing.T) {
		p := writeTS("c4.ts", `
export const r = route("GET", "/x/:id string; func init() {}", (_p, _req) => pure({ status: 200, headers: empty(), body: "" }));
export const main: IO<Unit> = pure(unit);
`)
		if _, errs := compile(root, p, false, optimisations("none")); len(errs) == 0 {
			t.Fatalf("expected C4 route param injection to be rejected")
		}
	})

	// C6: User-authored __c / __regex must be rejected.
	t.Run("C6_internal_name", func(t *testing.T) {
		p := writeTS("c6.ts", `
const x: Int = __c(1);
export const main: IO<Unit, never, "console"> = print(show(x));
`)
		if _, errs := compile(root, p, false, optimisations("none")); len(errs) == 0 {
			t.Fatalf("expected C6 user __c call to be rejected")
		}
	})

	// C7: Comment directives rejected, strings containing them allowed.
	t.Run("C7_directives", func(t *testing.T) {
		bad := writeTS("c7bad.ts", "///<reference path=\"x\"/>\nexport const main: IO<Unit> = pure(unit);\n")
		if _, errs := compile(root, bad, false, optimisations("none")); len(errs) == 0 {
			t.Fatalf("expected C7 triple-slash reference to be rejected")
		}
		good := writeTS("c7good.ts", "export const main: IO<Unit, never, \"console\"> = print(\"@ts-ignore /// <reference\");\n")
		if _, errs := compile(root, good, false, optimisations("none")); len(errs) > 0 {
			t.Fatalf("expected C7 string literal to be allowed, got: %v", errs)
		}
	})

	// C8: Sentinel strings inside Do-blocks and fused joins must not be corrupted.
	t.Run("C8_sentinel_literal_preserved", func(t *testing.T) {
		p := writeTS("c8.ts", `
export const main: IO<Unit, never, "console"> = Do(function* () {
	const s = "§zero§ §err§ §none§ §sep§";
	const j = join(list("a", "b").map((x) => x + "§sep§"), ",");
	yield* print(s + j);
	return unit;
});
`)
		code, errs := compile(root, p, false, optimisations(""))
		if len(errs) > 0 {
			t.Fatalf("expected C8 sentinel test to compile, got: %v", errs)
		}
		if !strings.Contains(string(code), `"§zero§ §err§ §none§ §sep§"`) || !strings.Contains(string(code), `"§sep§"`) {
			t.Fatalf("C8 corrupted user string literal containing sentinels:\n%s", code)
		}
	})
}
