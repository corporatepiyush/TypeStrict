const keep = (v: Between<0, 9>): Between<0, 9> => v;
const sc = schema<Between<0, 9>>();
const scl = schema<List<Between<0, 9>>>();
const back = (s: string): Result<Between<0, 9>, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<Between<0, 9>>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep(6);
  const b = keep(5);
  const c = keep(5);
  yield* print(show(list<Between<0, 9>>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<Between<0, 9>>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<Between<0, 9>>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
