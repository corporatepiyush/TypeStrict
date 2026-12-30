type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type Sub = { x: Int; y: string };
type T = { f0: Sub; f1: number; f2: Shape; f3: [Int, string] };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": {\"x\": 7, \"y\": \"s\"}, \"f1\": -5.5, \"f2\": {\"tag\": \"pt\"}, \"f3\": [7, \"t\"]}")));
  yield* print(show(read("{\"f0\":{\"x\":7,\"y\":\"s\"},\"f1\":-5.5,\"f2\":{\"tag\":\"pt\"},\"f3\":[7,\"t\"]}")));
  yield* print(match(read("{\"f0\": {\"x\": 7, \"y\": \"s\"}, \"f1\": -5.5, \"f2\": {\"tag\": \"pt\"}, \"f3\": [7, \"t\"]}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": {\"x\": 7, \"y\": \"s\"}, \"f1\": -5.5, \"f2\": {\"tag\": \"pt\"}, \"f3\": [7, \"t\"]}x")));
  yield* print(show(read("{\"f0\": {\"x\": 7, \"y\": \"s\"}, \"f2\": {\"tag\": \"pt\"}, \"f3\": [7, \"t\"]}")));
  yield* print(show(read("{\"f0\": {\"x\": 7, \"y\": \"s\"}, \"f1\": -5.5, \"f2\": {\"tag\": \"pt\"}, \"f3\": [7, \"t\"], \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": {\"x\": 7, \"y\": \"s\"}, \"f1\": \"x\", \"f2\": {\"tag\": \"pt\"}, \"f3\": [7, \"t\"]}")));
});
