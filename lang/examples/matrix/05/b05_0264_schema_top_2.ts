const sc = schema<List<Int>>();
const read = (s: string): Result<List<Int>, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("[]")));
  yield* print(show(read("[1,2,3]")));
  yield* print(show(read("[1,\"a\"]")));
  return yield* print(show(read("{}")));
});
