type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type Sub = { x: Int; y: string };
type T = { f0: Sub; f1: Shape; f2: [Int, string]; f3: List<Int> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": {\"x\": 9, \"y\": \"s\"}, \"f1\": {\"tag\": \"sq\", \"side\": 0}, \"f2\": [7, \"t\"], \"f3\": [2]}")));
  yield* print(show(read("{\"f0\":{\"x\":9,\"y\":\"s\"},\"f1\":{\"side\":0,\"tag\":\"sq\"},\"f2\":[7,\"t\"],\"f3\":[2]}")));
  yield* print(match(read("{\"f0\": {\"x\": 9, \"y\": \"s\"}, \"f1\": {\"tag\": \"sq\", \"side\": 0}, \"f2\": [7, \"t\"], \"f3\": [2]}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": {\"x\": 9, \"y\": \"s\"}, \"f1\": {\"tag\": \"sq\", \"side\": 0}, \"f2\": [7, \"t\"], \"f3\": [2]}x")));
  yield* print(show(read("{\"f0\": {\"x\": 9, \"y\": \"s\"}, \"f2\": [7, \"t\"], \"f3\": [2]}")));
  yield* print(show(read("{\"f0\": {\"x\": 9, \"y\": \"s\"}, \"f1\": {\"tag\": \"sq\", \"side\": 0}, \"f2\": [7, \"t\"], \"f3\": [2], \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": {\"x\": 9, \"y\": \"s\"}, \"f1\": \"sq\", \"f2\": [7, \"t\"], \"f3\": [2]}")));
});
