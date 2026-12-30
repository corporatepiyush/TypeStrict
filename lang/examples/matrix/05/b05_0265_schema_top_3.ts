const sc = schema<Option<Int>>();
const read = (s: string): Result<Option<Int>, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("3")));
  return yield* print(show(read("null")));
});
