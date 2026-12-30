const keep = (v: number): number => v;
const sc = schema<number>();
const scl = schema<List<number>>();
const back = (s: string): Result<number, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<number>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep(-2.5);
  const b = keep(1000000000000000000000.000000);
  const c = keep(0.125);
  yield* print(show(list<number>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<number>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<number>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
