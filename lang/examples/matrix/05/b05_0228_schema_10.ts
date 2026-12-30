type Color = "red" | "green";
type T = { f0: Color };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": \"green\"}")));
  yield* print(show(read("{\"f0\":\"green\"}")));
  yield* print(match(read("{\"f0\": \"green\"}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": \"green\"}x")));
  yield* print(show(read("{}")));
  yield* print(show(read("{\"f0\": \"green\", \"zz\": 1}")));
  yield* print(show(read("{\"f0\": 1}")));
  return yield* print(show(read("{\"f0\": \"blue\"}")));
});
