const keep = (v: Bytes): Bytes => v;
const all = Do(function* () {
  const a = keep(utf8("{}"));
  const b = keep(utf8("q\"uote"));
  const c = keep(utf8("{}"));
  yield* print(show(list<Bytes>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  return yield* print(a === keep(utf8("{}")));
});
export const main: Main = all;
