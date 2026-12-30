type Sub = { x: Int; y: string };
type T = { f0: Int; f1: Between<1, 9>; f2: Sub; f3: boolean };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": -9223372036854775808, \"f1\": 8, \"f2\": {\"x\": 7, \"y\": \"s\"}, \"f3\": true}")));
  yield* print(show(read("{\"f0\":-9223372036854775808,\"f1\":8,\"f2\":{\"x\":7,\"y\":\"s\"},\"f3\":true}")));
  yield* print(match(read("{\"f0\": -9223372036854775808, \"f1\": 8, \"f2\": {\"x\": 7, \"y\": \"s\"}, \"f3\": true}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": -9223372036854775808, \"f1\": 8, \"f2\": {\"x\": 7, \"y\": \"s\"}, \"f3\": true}x")));
  yield* print(show(read("{\"f0\": -9223372036854775808, \"f2\": {\"x\": 7, \"y\": \"s\"}, \"f3\": true}")));
  yield* print(show(read("{\"f0\": -9223372036854775808, \"f1\": 8, \"f2\": {\"x\": 7, \"y\": \"s\"}, \"f3\": true, \"zz\": 1}")));
  yield* print(show(read("{\"f0\": -9223372036854775808, \"f1\": true, \"f2\": {\"x\": 7, \"y\": \"s\"}, \"f3\": true}")));
  yield* print(show(read("{\"f0\": -9223372036854775808, \"f1\": 0, \"f2\": {\"x\": 7, \"y\": \"s\"}, \"f3\": true}")));
  return yield* print(show(read("{\"f0\": -9223372036854775808, \"f1\": 10, \"f2\": {\"x\": 7, \"y\": \"s\"}, \"f3\": true}")));
});
