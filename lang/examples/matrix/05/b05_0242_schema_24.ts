type Color = "red" | "green";
type Sub = { x: Int; y: string };
type T = { f0: boolean; f1: List<Sub>; f2: Color; f3: number };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": false, \"f1\": [{\"x\": 1, \"y\": \"\"}], \"f2\": \"red\", \"f3\": -9.875}")));
  yield* print(show(read("{\"f0\":false,\"f1\":[{\"x\":1,\"y\":\"\"}],\"f2\":\"red\",\"f3\":-9.875}")));
  yield* print(match(read("{\"f0\": false, \"f1\": [{\"x\": 1, \"y\": \"\"}], \"f2\": \"red\", \"f3\": -9.875}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": false, \"f1\": [{\"x\": 1, \"y\": \"\"}], \"f2\": \"red\", \"f3\": -9.875}x")));
  yield* print(show(read("{\"f0\": false, \"f1\": [{\"x\": 1, \"y\": \"\"}], \"f3\": -9.875}")));
  yield* print(show(read("{\"f0\": false, \"f1\": [{\"x\": 1, \"y\": \"\"}], \"f2\": \"red\", \"f3\": -9.875, \"zz\": 1}")));
  yield* print(show(read("{\"f0\": false, \"f1\": [{\"x\": 1, \"y\": \"\"}], \"f2\": 1, \"f3\": -9.875}")));
  return yield* print(show(read("{\"f0\": false, \"f1\": [{\"x\": 1, \"y\": \"\"}], \"f2\": \"blue\", \"f3\": -9.875}")));
});
