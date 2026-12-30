type Box<T> = { v: T; n: Int };
const keep = (v: Box<Byte>): Box<Byte> => v;
const all = Do(function* () {
  const a = keep({ v: 1, n: 1 });
  const b = keep({ v: 0, n: 2 });
  const c = keep({ v: 128, n: 2 });
  yield* print(show(list<Box<Byte>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Box<Byte>>(a, b, c)));
  yield* print(show(some<Box<Byte>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
