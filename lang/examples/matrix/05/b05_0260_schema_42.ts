type Sub = { x: Int; y: string };
type T = { f0: List<List<string>>; f1: List<Int>; f2: string; f3: number; f4: Between<1, 9>; f5: Sub };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [], \"f1\": [0, 6, 9], \"f2\": \"tab\\tnl\\n\", \"f3\": -21.375, \"f4\": 1, \"f5\": {\"x\": 6, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\":[],\"f1\":[0,6,9],\"f2\":\"tab\\tnl\\n\",\"f3\":-21.375,\"f4\":1,\"f5\":{\"x\":6,\"y\":\"s\"}}")));
  yield* print(match(read("{\"f0\": [], \"f1\": [0, 6, 9], \"f2\": \"tab\\tnl\\n\", \"f3\": -21.375, \"f4\": 1, \"f5\": {\"x\": 6, \"y\": \"s\"}}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [], \"f1\": [0, 6, 9], \"f2\": \"tab\\tnl\\n\", \"f3\": -21.375, \"f4\": 1, \"f5\": {\"x\": 6, \"y\": \"s\"}}x")));
  yield* print(show(read("{\"f0\": [], \"f1\": [0, 6, 9], \"f2\": \"tab\\tnl\\n\", \"f3\": -21.375, \"f5\": {\"x\": 6, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\": [], \"f1\": [0, 6, 9], \"f2\": \"tab\\tnl\\n\", \"f3\": -21.375, \"f4\": 1, \"f5\": {\"x\": 6, \"y\": \"s\"}, \"zz\": 1}")));
  yield* print(show(read("{\"f0\": [], \"f1\": [0, 6, 9], \"f2\": \"tab\\tnl\\n\", \"f3\": -21.375, \"f4\": true, \"f5\": {\"x\": 6, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\": [], \"f1\": [0, 6, 9], \"f2\": \"tab\\tnl\\n\", \"f3\": -21.375, \"f4\": 0, \"f5\": {\"x\": 6, \"y\": \"s\"}}")));
  return yield* print(show(read("{\"f0\": [], \"f1\": [0, 6, 9], \"f2\": \"tab\\tnl\\n\", \"f3\": -21.375, \"f4\": 10, \"f5\": {\"x\": 6, \"y\": \"s\"}}")));
});
