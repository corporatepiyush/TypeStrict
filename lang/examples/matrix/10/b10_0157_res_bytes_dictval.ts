const keep = (v: Result<Bytes, string>): Result<Bytes, string> => v;
const all = Do(function* () {
  const a = keep(ok<Bytes, string>(utf8("a")));
  const b = keep(err<string, Bytes>("日本"));
  const c = keep(ok<Bytes, string>(utf8("a")));
  const dv = dict<Int, Result<Bytes, string>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Result<Bytes, string>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  return yield* print(show(dv.fold(list<Result<Bytes, string>>(), (acc, _n, v) => acc.concat(list<Result<Bytes, string>>(v)))));
});
export const main: Main = all;
