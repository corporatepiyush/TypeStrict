type Color = "red" | "green";
type Sub = { x: Int; y: string };
type T = { f0: string; f1: Color; f2: boolean; f3: List<Sub> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": \"q\\\"b\\\\s\", \"f1\": \"green\", \"f2\": true, \"f3\": [{\"x\": 1, \"y\": \"\"}, {\"x\": 2, \"y\": \"z\"}]}")));
  yield* print(show(read("{\"f0\":\"q\\\"b\\\\s\",\"f1\":\"green\",\"f2\":true,\"f3\":[{\"x\":1,\"y\":\"\"},{\"x\":2,\"y\":\"z\"}]}")));
  yield* print(match(read("{\"f0\": \"q\\\"b\\\\s\", \"f1\": \"green\", \"f2\": true, \"f3\": [{\"x\": 1, \"y\": \"\"}, {\"x\": 2, \"y\": \"z\"}]}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": \"q\\\"b\\\\s\", \"f1\": \"green\", \"f2\": true, \"f3\": [{\"x\": 1, \"y\": \"\"}, {\"x\": 2, \"y\": \"z\"}]}x")));
  yield* print(show(read("{\"f1\": \"green\", \"f2\": true, \"f3\": [{\"x\": 1, \"y\": \"\"}, {\"x\": 2, \"y\": \"z\"}]}")));
  yield* print(show(read("{\"f0\": \"q\\\"b\\\\s\", \"f1\": \"green\", \"f2\": true, \"f3\": [{\"x\": 1, \"y\": \"\"}, {\"x\": 2, \"y\": \"z\"}], \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": 1, \"f1\": \"green\", \"f2\": true, \"f3\": [{\"x\": 1, \"y\": \"\"}, {\"x\": 2, \"y\": \"z\"}]}")));
});
