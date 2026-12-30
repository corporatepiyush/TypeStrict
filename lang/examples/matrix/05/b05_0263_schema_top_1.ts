const sc = schema<string>();
const read = (s: string): Result<string, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("\"a\"")));
  return yield* print(show(read("1")));
});
