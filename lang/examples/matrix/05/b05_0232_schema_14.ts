type Sub = { x: Int; y: string };
type T = { f0: [Int, string]; f1: Between<1, 9>; f2: Sub };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": [6, \"t\"], \"f1\": 2, \"f2\": {\"x\": 4, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\":[6,\"t\"],\"f1\":2,\"f2\":{\"x\":4,\"y\":\"s\"}}")));
  yield* print(match(read("{\"f0\": [6, \"t\"], \"f1\": 2, \"f2\": {\"x\": 4, \"y\": \"s\"}}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": [6, \"t\"], \"f1\": 2, \"f2\": {\"x\": 4, \"y\": \"s\"}}x")));
  yield* print(show(read("{\"f0\": [6, \"t\"], \"f2\": {\"x\": 4, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\": [6, \"t\"], \"f1\": 2, \"f2\": {\"x\": 4, \"y\": \"s\"}, \"zz\": 1}")));
  yield* print(show(read("{\"f0\": [6, \"t\"], \"f1\": true, \"f2\": {\"x\": 4, \"y\": \"s\"}}")));
  yield* print(show(read("{\"f0\": [6, \"t\"], \"f1\": 0, \"f2\": {\"x\": 4, \"y\": \"s\"}}")));
  return yield* print(show(read("{\"f0\": [6, \"t\"], \"f1\": 10, \"f2\": {\"x\": 4, \"y\": \"s\"}}")));
});
