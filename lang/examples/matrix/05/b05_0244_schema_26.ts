type T = { f0: [Int, string]; f1: Between<1, 9>; f2: boolean; f3: Int };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [0, \"t\"], \"f1\": 9, \"f2\": false, \"f3\": 9223372036854775807}")));
  yield* print(show(read("{\"f0\":[0,\"t\"],\"f1\":9,\"f2\":false,\"f3\":9223372036854775807}")));
  yield* print(match(read("{\"f0\": [0, \"t\"], \"f1\": 9, \"f2\": false, \"f3\": 9223372036854775807}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [0, \"t\"], \"f1\": 9, \"f2\": false, \"f3\": 9223372036854775807}x")));
  yield* print(show(read("{\"f0\": [0, \"t\"], \"f1\": 9, \"f2\": false}")));
  yield* print(show(read("{\"f0\": [0, \"t\"], \"f1\": 9, \"f2\": false, \"f3\": 9223372036854775807, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": [0, \"t\"], \"f1\": 9, \"f2\": false, \"f3\": \"1\"}")));
});
