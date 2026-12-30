type Sub = { x: Int; y: string };
type T = { f0: List<Sub>; f1: string; f2: List<List<string>>; f3: Sub; f4: List<Int>; f5: boolean };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [{\"x\": 1, \"y\": \"\"}, {\"x\": 2, \"y\": \"z\"}], \"f1\": \"é😀\", \"f2\": [], \"f3\": {\"x\": 9, \"y\": \"s\"}, \"f4\": [5, 0, 4], \"f5\": false}")));
  yield* print(show(read("{\"f0\":[{\"x\":1,\"y\":\"\"},{\"x\":2,\"y\":\"z\"}],\"f1\":\"é😀\",\"f2\":[],\"f3\":{\"x\":9,\"y\":\"s\"},\"f4\":[5,0,4],\"f5\":false}")));
  yield* print(match(read("{\"f0\": [{\"x\": 1, \"y\": \"\"}, {\"x\": 2, \"y\": \"z\"}], \"f1\": \"é😀\", \"f2\": [], \"f3\": {\"x\": 9, \"y\": \"s\"}, \"f4\": [5, 0, 4], \"f5\": false}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [{\"x\": 1, \"y\": \"\"}, {\"x\": 2, \"y\": \"z\"}], \"f1\": \"é😀\", \"f2\": [], \"f3\": {\"x\": 9, \"y\": \"s\"}, \"f4\": [5, 0, 4], \"f5\": false}x")));
  yield* print(show(read("{\"f1\": \"é😀\", \"f2\": [], \"f3\": {\"x\": 9, \"y\": \"s\"}, \"f4\": [5, 0, 4], \"f5\": false}")));
  yield* print(show(read("{\"f0\": [{\"x\": 1, \"y\": \"\"}, {\"x\": 2, \"y\": \"z\"}], \"f1\": \"é😀\", \"f2\": [], \"f3\": {\"x\": 9, \"y\": \"s\"}, \"f4\": [5, 0, 4], \"f5\": false, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": {}, \"f1\": \"é😀\", \"f2\": [], \"f3\": {\"x\": 9, \"y\": \"s\"}, \"f4\": [5, 0, 4], \"f5\": false}")));
});
