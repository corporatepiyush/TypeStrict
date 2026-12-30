type Color = "red" | "green";
type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type Sub = { x: Int; y: string };
type T = { f0: List<Sub>; f1: Shape; f2: string; f3: Color; f4: Int; f5: Sub };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [], \"f1\": {\"tag\": \"pt\"}, \"f2\": \"tab\\tnl\\n\", \"f3\": \"green\", \"f4\": -1, \"f5\": {\"x\": 7, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\":[],\"f1\":{\"tag\":\"pt\"},\"f2\":\"tab\\tnl\\n\",\"f3\":\"green\",\"f4\":-1,\"f5\":{\"x\":7,\"y\":\"s\"}}")));
  yield* print(match(read("{\"f0\": [], \"f1\": {\"tag\": \"pt\"}, \"f2\": \"tab\\tnl\\n\", \"f3\": \"green\", \"f4\": -1, \"f5\": {\"x\": 7, \"y\": \"s\"}}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [], \"f1\": {\"tag\": \"pt\"}, \"f2\": \"tab\\tnl\\n\", \"f3\": \"green\", \"f4\": -1, \"f5\": {\"x\": 7, \"y\": \"s\"}}x")));
  yield* print(show(read("{\"f0\": [], \"f1\": {\"tag\": \"pt\"}, \"f2\": \"tab\\tnl\\n\", \"f3\": \"green\", \"f5\": {\"x\": 7, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\": [], \"f1\": {\"tag\": \"pt\"}, \"f2\": \"tab\\tnl\\n\", \"f3\": \"green\", \"f4\": -1, \"f5\": {\"x\": 7, \"y\": \"s\"}, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": [], \"f1\": {\"tag\": \"pt\"}, \"f2\": \"tab\\tnl\\n\", \"f3\": \"green\", \"f4\": \"1\", \"f5\": {\"x\": 7, \"y\": \"s\"}}")));
});
