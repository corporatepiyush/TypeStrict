type T = { f0: [Int, string] };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [4, \"t\"]}")));
  yield* print(show(read("{\"f0\":[4,\"t\"]}")));
  yield* print(match(read("{\"f0\": [4, \"t\"]}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [4, \"t\"]}x")));
  yield* print(show(read("{}")));
  yield* print(show(read("{\"f0\": [4, \"t\"], \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": [1]}")));
});
