type Color = "red" | "green";
type Sub = { x: Int; y: string };
type T = { f0: Color; f1: [Int, string]; f2: Sub; f3: List<List<string>> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": \"green\", \"f1\": [4, \"t\"], \"f2\": {\"x\": 5, \"y\": \"s\"}, \"f3\": [[\"a\"], [\"a\", \"a\"]]}")));
  yield* print(show(read("{\"f0\":\"green\",\"f1\":[4,\"t\"],\"f2\":{\"x\":5,\"y\":\"s\"},\"f3\":[[\"a\"],[\"a\",\"a\"]]}")));
  yield* print(match(read("{\"f0\": \"green\", \"f1\": [4, \"t\"], \"f2\": {\"x\": 5, \"y\": \"s\"}, \"f3\": [[\"a\"], [\"a\", \"a\"]]}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": \"green\", \"f1\": [4, \"t\"], \"f2\": {\"x\": 5, \"y\": \"s\"}, \"f3\": [[\"a\"], [\"a\", \"a\"]]}x")));
  yield* print(show(read("{\"f0\": \"green\", \"f1\": [4, \"t\"], \"f2\": {\"x\": 5, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\": \"green\", \"f1\": [4, \"t\"], \"f2\": {\"x\": 5, \"y\": \"s\"}, \"f3\": [[\"a\"], [\"a\", \"a\"]], \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": \"green\", \"f1\": [4, \"t\"], \"f2\": {\"x\": 5, \"y\": \"s\"}, \"f3\": [1]}")));
});
