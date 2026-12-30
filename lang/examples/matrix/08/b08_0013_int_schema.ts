const keep = (v: Int): Int => v;
const sc = schema<Int>();
const scl = schema<List<Int>>();
const back = (s: string): Result<Int, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<Int>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep(2);
  const b = keep(-1);
  const c = keep(2);
  yield* print(show(list<Int>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<Int>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<Int>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
