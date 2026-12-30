type Color = "red" | "green";
type T = { f0: [Int, string]; f1: Int; f2: boolean; f3: Color };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": -9223372036854775808, \"f2\": false, \"f3\": \"red\"}")));
  yield* print(show(read("{\"f0\":[3,\"t\"],\"f1\":-9223372036854775808,\"f2\":false,\"f3\":\"red\"}")));
  yield* print(match(read("{\"f0\": [3, \"t\"], \"f1\": -9223372036854775808, \"f2\": false, \"f3\": \"red\"}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": -9223372036854775808, \"f2\": false, \"f3\": \"red\"}x")));
  yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": -9223372036854775808, \"f2\": false}")));
  yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": -9223372036854775808, \"f2\": false, \"f3\": \"red\", \"zz\": 1}")));
  yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": -9223372036854775808, \"f2\": false, \"f3\": 1}")));
  return yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": -9223372036854775808, \"f2\": false, \"f3\": \"blue\"}")));
});
