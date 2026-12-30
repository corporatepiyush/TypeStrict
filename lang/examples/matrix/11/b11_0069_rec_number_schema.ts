type RcNumber = { x: number; k: Int };
const keep = (v: RcNumber): RcNumber => v;
const sc = schema<RcNumber>();
const scl = schema<List<RcNumber>>();
const back = (s: string): Result<RcNumber, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<RcNumber>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep({ x: -2.5, k: 0 });
  const b = keep({ x: 1000000000000000000000.000000, k: 2 });
  const c = keep({ x: 0.125, k: 2 });
  yield* print(show(list<RcNumber>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<RcNumber>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<RcNumber>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
