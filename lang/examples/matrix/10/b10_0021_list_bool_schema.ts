const keep = (v: List<boolean>): List<boolean> => v;
const sc = schema<List<boolean>>();
const scl = schema<List<List<boolean>>>();
const back = (s: string): Result<List<boolean>, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<List<boolean>>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep(list<boolean>(false));
  const b = keep(list<boolean>());
  const c = keep(list<boolean>(false, true));
  yield* print(show(list<List<boolean>>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<List<boolean>>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<List<boolean>>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
