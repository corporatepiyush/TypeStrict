const keep = (v: [Int, string]): [Int, string] => v;
const sc = schema<[Int, string]>();
const scl = schema<List<[Int, string]>>();
const back = (s: string): Result<[Int, string], DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<[Int, string]>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep([-3, "9"]);
  const b = keep([-3, "{}"]);
  const c = keep([2, "日本"]);
  yield* print(show(list<[Int, string]>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<[Int, string]>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<[Int, string]>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
