type Color = "red" | "green";
type Shape = { tag: "sq"; side: Int } | { tag: "pt" };
type T = { f0: number; f1: Shape; f2: Color; f3: List<List<string>>; f4: List<Int>; f5: Int };
const sc = schema<T>();
const read = (s: string): Result<T, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(show(read("{\"f0\": -22.875, \"f1\": {\"tag\": \"sq\", \"side\": 1}, \"f2\": \"red\", \"f3\": [], \"f4\": [5, 5, 8], \"f5\": 530}")));
  yield* print(show(read("{\"f0\":-22.875,\"f1\":{\"side\":1,\"tag\":\"sq\"},\"f2\":\"red\",\"f3\":[],\"f4\":[5,5,8],\"f5\":530}")));
  yield* print(match(read("{\"f0\": -22.875, \"f1\": {\"tag\": \"sq\", \"side\": 1}, \"f2\": \"red\", \"f3\": [], \"f4\": [5, 5, 8], \"f5\": 530}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(show(read("")));
  yield* print(show(read("null")));
  yield* print(show(read("{\"f0\": -22.875, \"f1\": {\"tag\": \"sq\", \"side\": 1}, \"f2\": \"red\", \"f3\": [], \"f4\": [5, 5, 8], \"f5\": 530}x")));
  yield* print(show(read("{\"f0\": -22.875, \"f1\": {\"tag\": \"sq\", \"side\": 1}, \"f2\": \"red\", \"f3\": [], \"f5\": 530}")));
  yield* print(show(read("{\"f0\": -22.875, \"f1\": {\"tag\": \"sq\", \"side\": 1}, \"f2\": \"red\", \"f3\": [], \"f4\": [5, 5, 8], \"f5\": 530, \"zz\": 1}")));
  return yield* print(show(read("{\"f0\": -22.875, \"f1\": {\"tag\": \"sq\", \"side\": 1}, \"f2\": \"red\", \"f3\": [], \"f4\": 3, \"f5\": 530}")));
});
