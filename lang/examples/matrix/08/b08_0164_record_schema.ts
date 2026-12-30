type Flat = { n: Int; s: string };
const keep = (v: Flat): Flat => v;
const sc = schema<Flat>();
const scl = schema<List<Flat>>();
const back = (s: string): Result<Flat, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<Flat>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep({ n: -1, s: "日本" });
  const b = keep({ n: -1, s: "日本" });
  const c = keep({ n: 2, s: "x y" });
  yield* print(show(list<Flat>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<Flat>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<Flat>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
