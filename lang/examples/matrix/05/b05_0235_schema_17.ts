type T = { f0: List<Int>; f1: Int; f2: Between<1, 9>; f3: List<List<string>> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [3], \"f1\": 9223372036854775807, \"f2\": 6, \"f3\": []}")));
  yield* print(show(read("{\"f0\":[3],\"f1\":9223372036854775807,\"f2\":6,\"f3\":[]}")));
  yield* print(match(read("{\"f0\": [3], \"f1\": 9223372036854775807, \"f2\": 6, \"f3\": []}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [3], \"f1\": 9223372036854775807, \"f2\": 6, \"f3\": []}x")));
  yield* print(show(read("{\"f1\": 9223372036854775807, \"f2\": 6, \"f3\": []}")));
  yield* print(show(read("{\"f0\": [3], \"f1\": 9223372036854775807, \"f2\": 6, \"f3\": [], \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": 3, \"f1\": 9223372036854775807, \"f2\": 6, \"f3\": []}")));
});
