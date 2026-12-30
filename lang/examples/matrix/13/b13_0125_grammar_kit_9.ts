const L = lexer({ n: "\\d+", c: ",", s: ";", a: "a", b: "b", space: skip(" +") });
const n: Grammar<Int> = L.token("n").map((t) => t.text.parseInt().orElse(0));
const p = <T>(g: Grammar<T>, s: string): string => match(g.parse(s), { ok: (v) => "ok", err: (e) => `err ${e.error.column}` });
const show_ = (r: Result<List<Int>, ParseError>): string => match(r, { ok: (v) => show(v.value), err: (e) => `err ${e.error.column}` });
export const main: Main = Do(function* () {
  yield* print(show_(many(n).parse("4 4 5 2")));
  yield* print(show_(many1(n).parse("4 4 5 2")));
  yield* print(show_(sepBy(n, L.token("c")).parse("4,4,5,2")));
  yield* print(show_(sepBy1(n, L.token("c")).parse("4,4,5,2")));
  yield* print(show_(sepBy(n, L.token("c")).parse("4,4,5,2,")));
  yield* print(show_(many(n).then(L.token("s"), (items, _) => items).parse("4 4 5 2;")));
  yield* print(show_(many(enclosed(L.token("a"), n, L.token("b"))).parse("a4ba4ba5ba2b")));
  yield* print(match(optional(n).then(L.token("s"), (o, _) => o).parse(";"), { ok: (v) => show(v.value), err: (_) => "err" }));
  yield* print(match(optional(n).then(L.token("s"), (o, _) => o).parse("5;"), { ok: (v) => show(v.value), err: (_) => "err" }));
  yield* print(match(always(3).then(n, (x, y) => x * 100 + y).parse("7"), { ok: (v) => show(v.value), err: (_) => "err" }));
  return yield* print(p(many(n), "4 4 5 2 x"));
});
