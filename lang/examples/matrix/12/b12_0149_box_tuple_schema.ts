type Box<T> = { v: T; n: Int };
const keep = (v: Box<[Int, string]>): Box<[Int, string]> => v;
const sc = schema<Box<[Int, string]>>();
const scl = schema<List<Box<[Int, string]>>>();
const back = (s: string): Result<Box<[Int, string]>, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<Box<[Int, string]>>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep({ v: [-1, "é😀"], n: 0 });
  const b = keep({ v: [-1, ""], n: 0 });
  const c = keep({ v: [-3, "x y"], n: 0 });
  yield* print(show(list<Box<[Int, string]>>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<Box<[Int, string]>>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<Box<[Int, string]>>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
