type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type T = { f0: Shape };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": {\"tag\": \"pt\"}}")));
  yield* print(show(read("{\"f0\":{\"tag\":\"pt\"}}")));
  yield* print(match(read("{\"f0\": {\"tag\": \"pt\"}}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": {\"tag\": \"pt\"}}x")));
  yield* print(show(read("{}")));
  yield* print(show(read("{\"f0\": {\"tag\": \"pt\"}, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": \"sq\"}")));
});
