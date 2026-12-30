type Color = "red" | "green";
type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type T = { f0: Color; f1: string; f2: Int; f3: Between<1, 9>; f4: List<Int>; f5: Shape };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": \"green\", \"f1\": \"q\\\"b\\\\s\", \"f2\": 0, \"f3\": 7, \"f4\": [], \"f5\": {\"tag\": \"sq\", \"side\": 5}}")));
  yield* print(show(read("{\"f0\":\"green\",\"f1\":\"q\\\"b\\\\s\",\"f2\":0,\"f3\":7,\"f4\":[],\"f5\":{\"side\":5,\"tag\":\"sq\"}}")));
  yield* print(match(read("{\"f0\": \"green\", \"f1\": \"q\\\"b\\\\s\", \"f2\": 0, \"f3\": 7, \"f4\": [], \"f5\": {\"tag\": \"sq\", \"side\": 5}}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": \"green\", \"f1\": \"q\\\"b\\\\s\", \"f2\": 0, \"f3\": 7, \"f4\": [], \"f5\": {\"tag\": \"sq\", \"side\": 5}}x")));
  yield* print(show(read("{\"f1\": \"q\\\"b\\\\s\", \"f2\": 0, \"f3\": 7, \"f4\": [], \"f5\": {\"tag\": \"sq\", \"side\": 5}}")));
  yield* print(show(read("{\"f0\": \"green\", \"f1\": \"q\\\"b\\\\s\", \"f2\": 0, \"f3\": 7, \"f4\": [], \"f5\": {\"tag\": \"sq\", \"side\": 5}, \"zz\": 1}")));
  yield* print(show(read("{\"f0\": 1, \"f1\": \"q\\\"b\\\\s\", \"f2\": 0, \"f3\": 7, \"f4\": [], \"f5\": {\"tag\": \"sq\", \"side\": 5}}")));
  return yield* print(show(read("{\"f0\": \"blue\", \"f1\": \"q\\\"b\\\\s\", \"f2\": 0, \"f3\": 7, \"f4\": [], \"f5\": {\"tag\": \"sq\", \"side\": 5}}")));
});
