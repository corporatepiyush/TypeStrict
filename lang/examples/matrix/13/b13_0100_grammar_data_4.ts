const L = lexer({ num: "\\d+", name: "[a-z]+", open: "\\[", close: "\\]", comma: ",", colon: ":", semi: ";", space: skip("[ \\n]+") });
type V = { tag: "n"; n: Int } | { tag: "s"; s: string } | { tag: "l"; items: List<V> };
const value: Grammar<V> = recursive((value) => choice(
  L.token("num").map((t): V => ({ tag: "n", n: t.text.parseInt().orElse(0) })),
  L.token("name").map((t): V => ({ tag: "s", s: t.text })),
  enclosed(L.token("open"), sepBy(value, L.token("comma")), L.token("close")).map((items): V => ({ tag: "l", items }))));
const depth = (v: V): Int => match(v, { n: () => 0, s: () => 0, l: (x) => 1 + x.items.map(depth).maximum().orElse(0) });
const total = (v: V): Int => match(v, { n: (x) => x.n, s: () => 0, l: (x) => x.items.map(total).sum() });
export const main: Main = Do(function* () {
  yield* print(show(value.parse("[[[[] ,\n[31 ,\n39 ,\n31] ,\n26] ,\n[[78, 37, 97]] ,\nz], bc, []]").map((v) => v)));
  yield* print(match(value.parse("[[[[] ,\n[31 ,\n39 ,\n31] ,\n26] ,\n[[78, 37, 97]] ,\nz], bc, []]"), { ok: (r) => depth(r.value), err: (_) => -1 }));
  yield* print(match(value.parse("[[[[] ,\n[31 ,\n39 ,\n31] ,\n26] ,\n[[78, 37, 97]] ,\nz], bc, []]"), { ok: (r) => total(r.value), err: (_) => -1 }));
  return yield* print(match(value.parse("[[[[] ,\n[31 ,\n39 ,\n31] ,\n26] ,\n[[78, 37, 97]] ,\nz], bc, []]]"), { ok: (_) => "ok", err: (e) => `${e.error.line}` }));
});
