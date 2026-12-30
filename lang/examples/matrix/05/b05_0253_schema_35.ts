type Color = "red" | "green";
type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type T = { f0: number; f1: Color; f2: Shape; f3: Between<1, 9> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": 24.5, \"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 0}, \"f3\": 3}")));
  yield* print(show(read("{\"f0\":24.5,\"f1\":\"green\",\"f2\":{\"side\":0,\"tag\":\"sq\"},\"f3\":3}")));
  yield* print(match(read("{\"f0\": 24.5, \"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 0}, \"f3\": 3}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": 24.5, \"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 0}, \"f3\": 3}x")));
  yield* print(show(read("{\"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 0}, \"f3\": 3}")));
  yield* print(show(read("{\"f0\": 24.5, \"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 0}, \"f3\": 3, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": \"x\", \"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 0}, \"f3\": 3}")));
});
