type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type Sub = { x: Int; y: string };
type T = { f0: Sub; f1: Shape; f2: List<Sub>; f3: List<List<string>>; f4: List<Int>; f5: boolean };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": {\"x\": 2, \"y\": \"s\"}, \"f1\": {\"tag\": \"sq\", \"side\": 4}, \"f2\": [], \"f3\": [], \"f4\": [], \"f5\": false}")));
  yield* print(show(read("{\"f0\":{\"x\":2,\"y\":\"s\"},\"f1\":{\"side\":4,\"tag\":\"sq\"},\"f2\":[],\"f3\":[],\"f4\":[],\"f5\":false}")));
  yield* print(match(read("{\"f0\": {\"x\": 2, \"y\": \"s\"}, \"f1\": {\"tag\": \"sq\", \"side\": 4}, \"f2\": [], \"f3\": [], \"f4\": [], \"f5\": false}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": {\"x\": 2, \"y\": \"s\"}, \"f1\": {\"tag\": \"sq\", \"side\": 4}, \"f2\": [], \"f3\": [], \"f4\": [], \"f5\": false}x")));
  yield* print(show(read("{\"f0\": {\"x\": 2, \"y\": \"s\"}, \"f1\": {\"tag\": \"sq\", \"side\": 4}, \"f3\": [], \"f4\": [], \"f5\": false}")));
  yield* print(show(read("{\"f0\": {\"x\": 2, \"y\": \"s\"}, \"f1\": {\"tag\": \"sq\", \"side\": 4}, \"f2\": [], \"f3\": [], \"f4\": [], \"f5\": false, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": {\"x\": 2, \"y\": \"s\"}, \"f1\": {\"tag\": \"sq\", \"side\": 4}, \"f2\": {}, \"f3\": [], \"f4\": [], \"f5\": false}")));
});
