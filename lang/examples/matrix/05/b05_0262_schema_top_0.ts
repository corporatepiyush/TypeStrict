const sc = schema<Int>();
const read = (s: string): Result<Int, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("5")));
  yield* print(show(read("-0")));
  yield* print(show(read("5.5")));
  return yield* print(show(read("\"5\"")));
});
