const sc = schema<number>();
const read = (s: string): Result<number, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("2")));
  yield* print(show(read("2.5")));
  return yield* print(show(read("-1e3")));
});
