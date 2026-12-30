const keep = (v: boolean): boolean => v;
const sc = schema<boolean>();
const scl = schema<List<boolean>>();
const back = (s: string): Result<boolean, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<boolean>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep(true);
  const b = keep(true);
  const c = keep(true);
  yield* print(show(list<boolean>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<boolean>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<boolean>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
