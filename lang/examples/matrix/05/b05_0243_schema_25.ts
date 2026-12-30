type Color = "red" | "green";
type Sub = { x: Int; y: string };
type T = { f0: Color; f1: Int; f2: boolean; f3: Sub };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": \"red\", \"f1\": 783, \"f2\": true, \"f3\": {\"x\": 7, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\":\"red\",\"f1\":783,\"f2\":true,\"f3\":{\"x\":7,\"y\":\"s\"}}")));
  yield* print(match(read("{\"f0\": \"red\", \"f1\": 783, \"f2\": true, \"f3\": {\"x\": 7, \"y\": \"s\"}}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": \"red\", \"f1\": 783, \"f2\": true, \"f3\": {\"x\": 7, \"y\": \"s\"}}x")));
  yield* print(show(read("{\"f0\": \"red\", \"f1\": 783, \"f3\": {\"x\": 7, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\": \"red\", \"f1\": 783, \"f2\": true, \"f3\": {\"x\": 7, \"y\": \"s\"}, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": \"red\", \"f1\": 783, \"f2\": 0, \"f3\": {\"x\": 7, \"y\": \"s\"}}")));
});
