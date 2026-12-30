type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type Sub = { x: Int; y: string };
type T = { f0: [Int, string]; f1: Sub; f2: Shape; f3: Between<1, 9>; f4: boolean; f5: List<Int> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": {\"x\": 8, \"y\": \"s\"}, \"f2\": {\"tag\": \"pt\"}, \"f3\": 5, \"f4\": false, \"f5\": [1, 2, 9]}")));
  yield* print(show(read("{\"f0\":[3,\"t\"],\"f1\":{\"x\":8,\"y\":\"s\"},\"f2\":{\"tag\":\"pt\"},\"f3\":5,\"f4\":false,\"f5\":[1,2,9]}")));
  yield* print(match(read("{\"f0\": [3, \"t\"], \"f1\": {\"x\": 8, \"y\": \"s\"}, \"f2\": {\"tag\": \"pt\"}, \"f3\": 5, \"f4\": false, \"f5\": [1, 2, 9]}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": {\"x\": 8, \"y\": \"s\"}, \"f2\": {\"tag\": \"pt\"}, \"f3\": 5, \"f4\": false, \"f5\": [1, 2, 9]}x")));
  yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": {\"x\": 8, \"y\": \"s\"}, \"f2\": {\"tag\": \"pt\"}, \"f3\": 5, \"f4\": false}")));
  yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": {\"x\": 8, \"y\": \"s\"}, \"f2\": {\"tag\": \"pt\"}, \"f3\": 5, \"f4\": false, \"f5\": [1, 2, 9], \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": [3, \"t\"], \"f1\": {\"x\": 8, \"y\": \"s\"}, \"f2\": {\"tag\": \"pt\"}, \"f3\": 5, \"f4\": false, \"f5\": 3}")));
});
