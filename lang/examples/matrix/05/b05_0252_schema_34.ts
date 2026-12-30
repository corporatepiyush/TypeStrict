type Color = "red" | "green";
type Sub = { x: Int; y: string };
type T = { f0: Color; f1: number; f2: string; f3: Sub };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": \"green\", \"f1\": -5.125, \"f2\": \"q\\\"b\\\\s\", \"f3\": {\"x\": 4, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\":\"green\",\"f1\":-5.125,\"f2\":\"q\\\"b\\\\s\",\"f3\":{\"x\":4,\"y\":\"s\"}}")));
  yield* print(match(read("{\"f0\": \"green\", \"f1\": -5.125, \"f2\": \"q\\\"b\\\\s\", \"f3\": {\"x\": 4, \"y\": \"s\"}}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": \"green\", \"f1\": -5.125, \"f2\": \"q\\\"b\\\\s\", \"f3\": {\"x\": 4, \"y\": \"s\"}}x")));
  yield* print(show(read("{\"f1\": -5.125, \"f2\": \"q\\\"b\\\\s\", \"f3\": {\"x\": 4, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\": \"green\", \"f1\": -5.125, \"f2\": \"q\\\"b\\\\s\", \"f3\": {\"x\": 4, \"y\": \"s\"}, \"zz\": 1}")));
  yield* print(show(read("{\"f0\": 1, \"f1\": -5.125, \"f2\": \"q\\\"b\\\\s\", \"f3\": {\"x\": 4, \"y\": \"s\"}}")));
  return yield* print(show(read("{\"f0\": \"blue\", \"f1\": -5.125, \"f2\": \"q\\\"b\\\\s\", \"f3\": {\"x\": 4, \"y\": \"s\"}}")));
});
