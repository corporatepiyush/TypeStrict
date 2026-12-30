type Flat = { n: Int; s: string };
const keep = (v: Option<Flat>): Option<Flat> => v;
const sc = schema<Option<Flat>>();
const scl = schema<List<Option<Flat>>>();
const back = (s: string): Result<Option<Flat>, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<Option<Flat>>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep(some<Flat>({ n: 2, s: "back\\slash" }));
  const b = keep(some<Flat>({ n: -3, s: "bee" }));
  const c = keep(some<Flat>({ n: -3, s: "back\\slash" }));
  yield* print(show(list<Option<Flat>>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<Option<Flat>>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<Option<Flat>>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
