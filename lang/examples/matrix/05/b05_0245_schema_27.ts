type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type T = { f0: Int; f1: Between<1, 9>; f2: Shape; f3: boolean };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": 800, \"f1\": 3, \"f2\": {\"tag\": \"sq\", \"side\": 0}, \"f3\": false}")));
  yield* print(show(read("{\"f0\":800,\"f1\":3,\"f2\":{\"side\":0,\"tag\":\"sq\"},\"f3\":false}")));
  yield* print(match(read("{\"f0\": 800, \"f1\": 3, \"f2\": {\"tag\": \"sq\", \"side\": 0}, \"f3\": false}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": 800, \"f1\": 3, \"f2\": {\"tag\": \"sq\", \"side\": 0}, \"f3\": false}x")));
  yield* print(show(read("{\"f0\": 800, \"f1\": 3, \"f3\": false}")));
  yield* print(show(read("{\"f0\": 800, \"f1\": 3, \"f2\": {\"tag\": \"sq\", \"side\": 0}, \"f3\": false, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": 800, \"f1\": 3, \"f2\": \"sq\", \"f3\": false}")));
});
