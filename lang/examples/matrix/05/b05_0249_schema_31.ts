type T = { f0: number; f1: Between<1, 9>; f2: List<List<string>>; f3: boolean };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": 2.0, \"f1\": 9, \"f2\": [[\"a\", \"a\"], [\"a\", \"a\"]], \"f3\": false}")));
  yield* print(show(read("{\"f0\":2,\"f1\":9,\"f2\":[[\"a\",\"a\"],[\"a\",\"a\"]],\"f3\":false}")));
  yield* print(match(read("{\"f0\": 2.0, \"f1\": 9, \"f2\": [[\"a\", \"a\"], [\"a\", \"a\"]], \"f3\": false}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": 2.0, \"f1\": 9, \"f2\": [[\"a\", \"a\"], [\"a\", \"a\"]], \"f3\": false}x")));
  yield* print(show(read("{\"f0\": 2.0, \"f1\": 9, \"f2\": [[\"a\", \"a\"], [\"a\", \"a\"]]}")));
  yield* print(show(read("{\"f0\": 2.0, \"f1\": 9, \"f2\": [[\"a\", \"a\"], [\"a\", \"a\"]], \"f3\": false, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": 2.0, \"f1\": 9, \"f2\": [[\"a\", \"a\"], [\"a\", \"a\"]], \"f3\": 0}")));
});
