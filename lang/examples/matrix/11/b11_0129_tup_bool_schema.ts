const keep = (v: [boolean, Int]): [boolean, Int] => v;
const sc = schema<[boolean, Int]>();
const scl = schema<List<[boolean, Int]>>();
const back = (s: string): Result<[boolean, Int], DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<[boolean, Int]>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep([true, 2]);
  const b = keep([false, 1]);
  const c = keep([true, 2]);
  yield* print(show(list<[boolean, Int]>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<[boolean, Int]>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<[boolean, Int]>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
