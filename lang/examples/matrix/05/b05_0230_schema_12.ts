type T = { f0: Int; f1: string; f2: boolean };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": 0, \"f1\": \"two words\", \"f2\": false}")));
  yield* print(show(read("{\"f0\":0,\"f1\":\"two words\",\"f2\":false}")));
  yield* print(match(read("{\"f0\": 0, \"f1\": \"two words\", \"f2\": false}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": 0, \"f1\": \"two words\", \"f2\": false}x")));
  yield* print(show(read("{\"f0\": 0, \"f2\": false}")));
  yield* print(show(read("{\"f0\": 0, \"f1\": \"two words\", \"f2\": false, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": 0, \"f1\": 1, \"f2\": false}")));
});
