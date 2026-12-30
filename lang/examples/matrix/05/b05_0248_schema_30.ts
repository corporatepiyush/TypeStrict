type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type T = { f0: string; f1: Shape; f2: boolean; f3: List<List<string>> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": \"é😀\", \"f1\": {\"tag\": \"sq\", \"side\": 0}, \"f2\": false, \"f3\": [[\"a\"]]}")));
  yield* print(show(read("{\"f0\":\"é😀\",\"f1\":{\"side\":0,\"tag\":\"sq\"},\"f2\":false,\"f3\":[[\"a\"]]}")));
  yield* print(match(read("{\"f0\": \"é😀\", \"f1\": {\"tag\": \"sq\", \"side\": 0}, \"f2\": false, \"f3\": [[\"a\"]]}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": \"é😀\", \"f1\": {\"tag\": \"sq\", \"side\": 0}, \"f2\": false, \"f3\": [[\"a\"]]}x")));
  yield* print(show(read("{\"f0\": \"é😀\", \"f2\": false, \"f3\": [[\"a\"]]}")));
  yield* print(show(read("{\"f0\": \"é😀\", \"f1\": {\"tag\": \"sq\", \"side\": 0}, \"f2\": false, \"f3\": [[\"a\"]], \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": \"é😀\", \"f1\": \"sq\", \"f2\": false, \"f3\": [[\"a\"]]}")));
});
