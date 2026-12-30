type Color = "red" | "green";
type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type Sub = { x: Int; y: string };
type T = { f0: List<Sub>; f1: Color; f2: Shape };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [{\"x\": 1, \"y\": \"\"}], \"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 4}}")));
  yield* print(show(read("{\"f0\":[{\"x\":1,\"y\":\"\"}],\"f1\":\"green\",\"f2\":{\"side\":4,\"tag\":\"sq\"}}")));
  yield* print(match(read("{\"f0\": [{\"x\": 1, \"y\": \"\"}], \"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 4}}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [{\"x\": 1, \"y\": \"\"}], \"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 4}}x")));
  yield* print(show(read("{\"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 4}}")));
  yield* print(show(read("{\"f0\": [{\"x\": 1, \"y\": \"\"}], \"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 4}, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": {}, \"f1\": \"green\", \"f2\": {\"tag\": \"sq\", \"side\": 4}}")));
});
