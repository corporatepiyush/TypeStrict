const sc = schema<[Int, boolean]>();
const read = (s: string): Result<[Int, boolean], DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("[1,true]")));
  return yield* print(show(read("[1,true,2]")));
});
