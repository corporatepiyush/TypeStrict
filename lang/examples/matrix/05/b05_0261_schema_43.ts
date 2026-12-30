type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type T = { f0: Shape; f1: [Int, string]; f2: number; f3: List<Int>; f4: List<List<string>>; f5: boolean };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": {\"tag\": \"pt\"}, \"f1\": [5, \"t\"], \"f2\": -5.125, \"f3\": [4], \"f4\": [], \"f5\": false}")));
  yield* print(show(read("{\"f0\":{\"tag\":\"pt\"},\"f1\":[5,\"t\"],\"f2\":-5.125,\"f3\":[4],\"f4\":[],\"f5\":false}")));
  yield* print(match(read("{\"f0\": {\"tag\": \"pt\"}, \"f1\": [5, \"t\"], \"f2\": -5.125, \"f3\": [4], \"f4\": [], \"f5\": false}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": {\"tag\": \"pt\"}, \"f1\": [5, \"t\"], \"f2\": -5.125, \"f3\": [4], \"f4\": [], \"f5\": false}x")));
  yield* print(show(read("{\"f0\": {\"tag\": \"pt\"}, \"f1\": [5, \"t\"], \"f2\": -5.125, \"f4\": [], \"f5\": false}")));
  yield* print(show(read("{\"f0\": {\"tag\": \"pt\"}, \"f1\": [5, \"t\"], \"f2\": -5.125, \"f3\": [4], \"f4\": [], \"f5\": false, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": {\"tag\": \"pt\"}, \"f1\": [5, \"t\"], \"f2\": -5.125, \"f3\": 3, \"f4\": [], \"f5\": false}")));
});
