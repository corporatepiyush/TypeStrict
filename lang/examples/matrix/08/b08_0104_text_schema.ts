const keep = (v: string): string => v;
const sc = schema<string>();
const scl = schema<List<string>>();
const back = (s: string): Result<string, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<string>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep("new\nline");
  const b = keep("<a&b>");
  const c = keep("10");
  yield* print(show(list<string>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<string>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<string>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
