type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type T = { f0: List<Int>; f1: [Int, string]; f2: string; f3: Shape };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [8, 0], \"f1\": [1, \"t\"], \"f2\": \"\", \"f3\": {\"tag\": \"sq\", \"side\": 1}}")));
  yield* print(show(read("{\"f0\":[8,0],\"f1\":[1,\"t\"],\"f2\":\"\",\"f3\":{\"side\":1,\"tag\":\"sq\"}}")));
  yield* print(match(read("{\"f0\": [8, 0], \"f1\": [1, \"t\"], \"f2\": \"\", \"f3\": {\"tag\": \"sq\", \"side\": 1}}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [8, 0], \"f1\": [1, \"t\"], \"f2\": \"\", \"f3\": {\"tag\": \"sq\", \"side\": 1}}x")));
  yield* print(show(read("{\"f0\": [8, 0], \"f1\": [1, \"t\"], \"f3\": {\"tag\": \"sq\", \"side\": 1}}")));
  yield* print(show(read("{\"f0\": [8, 0], \"f1\": [1, \"t\"], \"f2\": \"\", \"f3\": {\"tag\": \"sq\", \"side\": 1}, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": [8, 0], \"f1\": [1, \"t\"], \"f2\": 1, \"f3\": {\"tag\": \"sq\", \"side\": 1}}")));
});
