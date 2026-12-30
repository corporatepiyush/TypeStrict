type Color = "red" | "green";
type T = { f0: string; f1: Between<1, 9>; f2: Int; f3: Color };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": \"two words\", \"f1\": 9, \"f2\": 9223372036854775807, \"f3\": \"red\"}")));
  yield* print(show(read("{\"f0\":\"two words\",\"f1\":9,\"f2\":9223372036854775807,\"f3\":\"red\"}")));
  yield* print(match(read("{\"f0\": \"two words\", \"f1\": 9, \"f2\": 9223372036854775807, \"f3\": \"red\"}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": \"two words\", \"f1\": 9, \"f2\": 9223372036854775807, \"f3\": \"red\"}x")));
  yield* print(show(read("{\"f0\": \"two words\", \"f1\": 9, \"f3\": \"red\"}")));
  yield* print(show(read("{\"f0\": \"two words\", \"f1\": 9, \"f2\": 9223372036854775807, \"f3\": \"red\", \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": \"two words\", \"f1\": 9, \"f2\": \"1\", \"f3\": \"red\"}")));
});
