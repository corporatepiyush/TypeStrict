type T = { f0: List<List<string>> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [[], [\"a\", \"a\"]]}")));
  yield* print(show(read("{\"f0\":[[],[\"a\",\"a\"]]}")));
  yield* print(match(read("{\"f0\": [[], [\"a\", \"a\"]]}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [[], [\"a\", \"a\"]]}x")));
  yield* print(show(read("{}")));
  yield* print(show(read("{\"f0\": [[], [\"a\", \"a\"]], \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": [1]}")));
});
