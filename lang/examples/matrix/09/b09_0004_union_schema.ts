type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Un): Un => v;
const sc = schema<Un>();
const scl = schema<List<Un>>();
const back = (s: string): Result<Un, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<Un>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep({ tag: "nil" });
  const b = keep({ tag: "str", s: "a" });
  const c = keep({ tag: "num", n: -1 });
  yield* print(show(list<Un>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<Un>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<Un>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
