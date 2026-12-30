type In = { b: Int; c: List<Int> };
type T = { a: In; d: List<In> };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"a\":{\"c\":[]},\"d\":[]}")));
  yield* print(show(read("{\"a\":{\"b\":\"x\",\"c\":[]},\"d\":[]}")));
  yield* print(show(read("{\"a\":{\"b\":1,\"c\":[],\"z\":1},\"d\":[]}")));
  yield* print(show(read("{\"a\":{\"b\":1,\"b\":2,\"c\":[]},\"d\":[]}")));
  yield* print(show(read("{\"a\":{\"b\":1,\"c\":[1,\"2\"]},\"d\":[]}")));
  yield* print(show(read("{\"a\":{\"b\":1,\"c\":[]},\"d\":[{\"b\":1,\"c\":[]},{\"b\":true,\"c\":[]}]}")));
  return yield* print(show(read("{\"a\":1,\"d\":[]}")));
});
