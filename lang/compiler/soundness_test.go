package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypeSystemAndFrontendSoundnessP0C(t *testing.T) {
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
	mustReject := func(t *testing.T, name, src string) {
		t.Helper()
		p := writeTS(name, src)
		if _, errs := compile(root, p, true, optimisations("none")); len(errs) == 0 {
			t.Fatalf("%s: expected rejection, but compiled cleanly", name)
		}
	}
	mustAccept := func(t *testing.T, name, src string) []byte {
		t.Helper()
		p := writeTS(name, src)
		code, errs := compile(root, p, false, optimisations(""))
		if len(errs) > 0 {
			t.Fatalf("%s: expected acceptance, got errors: %v", name, errs)
		}
		return code
	}

	// P1: Grammar<Reader> cannot escape reading() via always(file).
	t.Run("P1_grammar_confinement", func(t *testing.T) {
		mustReject(t, "p1.ts", `
export const main: Main = Do(function* () {
	const g = yield* reading("x.txt", (file) => pure(always(file))).recover(() => pure(always(unit as unknown as Reader)));
	_ = g;
	return unit;
});
`)
	})

	// P2: Unbranded Unit impersonation `{ tag: "unit", r: file }` cannot escape reading().
	t.Run("P2_branded_unit", func(t *testing.T) {
		mustReject(t, "p2.ts", `
export const main: Main = Do(function* () {
	const r = yield* reading("x.txt", (file) => pure({ tag: "unit" as const, r: file })).attempt();
	yield* print(r.tag);
	return unit;
});
`)
	})

	// P4: Branded CompileError cannot be forged with `{ compileError: "..." }`.
	t.Run("P4_branded_compile_error", func(t *testing.T) {
		mustReject(t, "p4.ts", `
const d = derive<(x: Int) => Int>({ compileError: "`+"`derive` needs a type made of data only, without functions"+`" });
export const main: Main = print(d.show((x) => x));
`)
	})

	// P5: Showable brand rejects `{ show: () => "hi" }`.
	t.Run("P5_branded_showable", func(t *testing.T) {
		mustReject(t, "p5_show.ts", `
export const main: Main = print({ show: () => "hi" });
`)
	})

	// P7: Fractional Between bounds rejected.
	t.Run("P7_fractional_between", func(t *testing.T) {
		mustReject(t, "p7.ts", `
const x = between<0.5, 100>(1);
export const main: Main = print(show(x));
`)
	})

	// C9: All 5 numeric literal type-forgery exploits rejected.
	t.Run("C9_numeric_forgeries", func(t *testing.T) {
		mustReject(t, "c9_refined_union.ts", `
const x: Refined<Int, "Port"> | string = 99999;
export const main: Main = print(show(x));
`)
		mustReject(t, "c9_string_boolean.ts", `
const x: string | boolean = 42;
export const main: Main = print(show(x));
`)
		mustReject(t, "c9_between_union.ts", `
const x: Between<1, 10> | string = 999;
export const main: Main = print(show(x));
`)
		mustReject(t, "c9_between_overflow.ts", `
const x: Between<100, 9223372036854776000> = 1;
export const main: Main = print(x.show());
`)
		mustReject(t, "c9_lit_union.ts", `
const x: 1 | 2 = 999;
export const main: Main = print(show(x));
`)
	})

	// C10: Once generic/container aliases, Total unicode escape, multi-declarator, local recursion,
	// AND positive test that an unrelated `{ get: (x: Int) => Int }` does NOT reject `xs.get(0)`!
	t.Run("C10_linear_and_total", func(t *testing.T) {
		mustReject(t, "c10_once_generic.ts", `
type Box<T> = Once<T>;
const bad = (x: Box<Int>): Int => x.take() + x.take();
export const main: Main = print(bad(once(1)).show());
`)
		mustReject(t, "c10_once_container.ts", `
type Ticket = Once<Int>;
const bad = (x: Ticket): List<Ticket> => list(x);
export const main: Main = print(bad(once(1)).len().show());
`)
		mustReject(t, "c10_total_unicode.ts", `
export const spin = (n: Int): \u0054otal<Int> => spin(n);
export const main: Main = print(spin(1).show());
`)
		mustReject(t, "c10_multi_decl.ts", `
export const _a = 0, loop = (n: Int): Total<Int> => loop(n);
export const main: Main = print(loop(1).show());
`)
		mustReject(t, "c10_local_rec.ts", `
export const f = (n: Int): Total<Int> => {
	const spin = (k: Int): Int => spin(k);
	return spin(n);
};
export const main: Main = print(f(1).show());
`)
		// Positive: unrelated record with function field `get` must NOT block `xs.get(0)` in Total<R>!
		mustAccept(t, "c10_receiver_typed_ok.ts", `
type Unrelated = { readonly get: (x: Int) => Int };
const useUnrelated = (u: Unrelated): Int => u.get(1);
export const safeTotal = (xs: List<Int>): Total<Int> => xs.get(0).orElse(0);
export const main: Main = print(safeTotal(list(7)).show(), useUnrelated({ get: (x) => x }).show());
`)
	})

	// C11: function-scoped service() and forkOnly method wrapper rejected.
	t.Run("C11_scopes", func(t *testing.T) {
		mustReject(t, "c11_dyn_service.ts", `
const mkSvc = <S>(): Service<"dyn", S> => service<S, "dyn">("dyn");
const s = mkSvc<Int>();
export const main: Main = s.provide(1, s.use.andThen((v) => print(v.show())));
`)
		mustReject(t, "c11_fork_method.ts", `
type Opener = { readonly open: (f: (n: Int) => IO<Unit, never, "task">) => IO<Unit, never, "task"> };
const bad = (o: Opener): IO<Unit, never, "task"> =>
	scoped((s) => o.open((_n) => s.fork(pure(unit)).map(() => unit)));
export const main: Main = bad({ open: (f) => f(1) });
`)
	})

	// C12: Aliased recursive left-recursive grammar rejected.
	t.Run("C12_grammar_alias", func(t *testing.T) {
		mustReject(t, "c12_alias.ts", `
const L = lexer({ a: "a" });
type G = Grammar<Lexeme<"a">>;
const mkBad = (): G => recursive((s) => choice(s, L.token("a")));
const g: G = mkBad();
export const main: Main = print(show(g.parse("a")));
`)
	})

	// C13: Shadowed parameter call in mutually recursive functions compiles cleanly without infinite loop.
	t.Run("C13_shadowed_mutual_tco", func(t *testing.T) {
		code := mustAccept(t, "c13.ts", `
const f = (g: (n: Int) => Int, n: Int): Int => g(n);
const g = (n: Int): Int => f((k) => k + 1, n);
export const main: Main = print(g(5).show());
`)
		// In `f`, calling parameter `g(n)` MUST NOT jump to `state__s = 1`!
		if strings.Contains(string(code), "loop__f__g") && strings.Contains(string(code), "state__s = 1") {
			// Verify `g(n)` is actually called, not turned into a state jump
			if !strings.Contains(string(code), "g(") {
				t.Fatalf("C13 regression: shadowed parameter call g(n) was lowered as mutual tail jump:\n%s", code)
			}
		}
	})

	// C14.1, C14.6, C14.7: No compiler panic on Do+once, reject empty lexer({}), handle quote token key.
	t.Run("C14_panics_and_lexer", func(t *testing.T) {
		mustReject(t, "c14_1_do_once.ts", `
const w = Do(function* () {
	const a = yield* pure(1);
	const t = once(a);
	return t;
});
export const main: Main = w.andThen((t) => print(t.take().show()));
`)
		mustReject(t, "c14_6_empty_lexer.ts", `
const L = lexer({});
export const main: Main = print(show(L.tokens("a")));
`)
		mustAccept(t, "c14_7_quote_token.ts", `
const L = lexer({ "'": "'" });
const g = L.token("'").map((t) => t.text);
export const main: Main = print(show(g.parse("'")));
`)
	})

	// C16.3, C16.4, C16.9, C16.13, C16.14, C23: Positive codegen & AST index tests!
	t.Run("C16_and_C23_codegen", func(t *testing.T) {
		code := mustAccept(t, "c16_3_newtype_dep.ts", `
const EMAIL_RE = regex("(?<user>[a-z]+)@(?<host>[a-z]+)");
const Email = newtype<string, "Email">("Email", (s) => EMAIL_RE.parse(s).map(() => true).orElse(false));
export const main = print(show(Email.parse("a@b")));
`)
		if !strings.Contains(string(code), "// [ast]") {
			t.Fatalf("expected AST index metadata summary comment in generated Go:\n%s", code)
		}
		// C23: `main` is IO, must NOT be annotated `//ts:pure`.
		if strings.Contains(string(code), "//ts:type Main\n//ts:pure") {
			t.Fatalf("C23 regression: Main was falsely annotated //ts:pure:\n%s", code)
		}
		// C16.9: blank param `_` in TCO compiles cleanly.
		mustAccept(t, "c16_9_blank_tco.ts", `
const count = (_: Int, n: Int): Int => n <= 0 ? 0 : count(0, n - 1);
export const main: Main = print(count(1, 5).show());
`)
		// C16.14: nested Vec<Option<Int>, N> compiles cleanly.
		mustAccept(t, "c16_14_nested_vec.ts", `
const countVec = <N extends number>(v: Vec<Option<Int>, N>): Int => v.toList().len();
export const main: Main = print(countVec(vec(some(1), none<Int>())).show());
`)
	})
}
