type Sub = { x: Int; y: string };
type T = { f0: string; f1: Sub; f2: Between<1, 9>; f3: number };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": \"a\", \"f1\": {\"x\": 1, \"y\": \"s\"}, \"f2\": 2, \"f3\": 15.125}")));
  yield* print(show(read("{\"f0\":\"a\",\"f1\":{\"x\":1,\"y\":\"s\"},\"f2\":2,\"f3\":15.125}")));
  yield* print(match(read("{\"f0\": \"a\", \"f1\": {\"x\": 1, \"y\": \"s\"}, \"f2\": 2, \"f3\": 15.125}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": \"a\", \"f1\": {\"x\": 1, \"y\": \"s\"}, \"f2\": 2, \"f3\": 15.125}x")));
  yield* print(show(read("{\"f0\": \"a\", \"f1\": {\"x\": 1, \"y\": \"s\"}, \"f2\": 2}")));
  yield* print(show(read("{\"f0\": \"a\", \"f1\": {\"x\": 1, \"y\": \"s\"}, \"f2\": 2, \"f3\": 15.125, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": \"a\", \"f1\": {\"x\": 1, \"y\": \"s\"}, \"f2\": 2, \"f3\": \"x\"}")));
});
