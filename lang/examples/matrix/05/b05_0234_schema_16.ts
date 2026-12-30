type Sub = { x: Int; y: string };
type T = { f0: boolean; f1: string; f2: Int; f3: Sub };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": true, \"f1\": \"q\\\"b\\\\s\", \"f2\": -1, \"f3\": {\"x\": 5, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\":true,\"f1\":\"q\\\"b\\\\s\",\"f2\":-1,\"f3\":{\"x\":5,\"y\":\"s\"}}")));
  yield* print(match(read("{\"f0\": true, \"f1\": \"q\\\"b\\\\s\", \"f2\": -1, \"f3\": {\"x\": 5, \"y\": \"s\"}}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": true, \"f1\": \"q\\\"b\\\\s\", \"f2\": -1, \"f3\": {\"x\": 5, \"y\": \"s\"}}x")));
  yield* print(show(read("{\"f0\": true, \"f1\": \"q\\\"b\\\\s\", \"f3\": {\"x\": 5, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\": true, \"f1\": \"q\\\"b\\\\s\", \"f2\": -1, \"f3\": {\"x\": 5, \"y\": \"s\"}, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": true, \"f1\": \"q\\\"b\\\\s\", \"f2\": \"1\", \"f3\": {\"x\": 5, \"y\": \"s\"}}")));
});
