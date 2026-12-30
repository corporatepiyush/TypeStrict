type T = { f0: Between<1, 9> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": 4}")));
  yield* print(show(read("{\"f0\":4}")));
  yield* print(match(read("{\"f0\": 4}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": 4}x")));
  yield* print(show(read("{}")));
  yield* print(show(read("{\"f0\": 4, \"zz\": 1}")));
  yield* print(show(read("{\"f0\": true}")));
  yield* print(show(read("{\"f0\": 0}")));
  return yield* print(show(read("{\"f0\": 10}")));
});
