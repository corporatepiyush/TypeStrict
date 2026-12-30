const sc = schema<boolean>();
const read = (s: string): Result<boolean, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("true")));
  return yield* print(show(read("false")));
});
