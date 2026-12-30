type T = { f0: number; f1: List<Int>; f2: List<List<string>> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": 9.0, \"f1\": [8, 2, 3], \"f2\": [[\"a\"]]}")));
  yield* print(show(read("{\"f0\":9,\"f1\":[8,2,3],\"f2\":[[\"a\"]]}")));
  yield* print(match(read("{\"f0\": 9.0, \"f1\": [8, 2, 3], \"f2\": [[\"a\"]]}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": 9.0, \"f1\": [8, 2, 3], \"f2\": [[\"a\"]]}x")));
  yield* print(show(read("{\"f0\": 9.0, \"f1\": [8, 2, 3]}")));
  yield* print(show(read("{\"f0\": 9.0, \"f1\": [8, 2, 3], \"f2\": [[\"a\"]], \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": 9.0, \"f1\": [8, 2, 3], \"f2\": [1]}")));
});
