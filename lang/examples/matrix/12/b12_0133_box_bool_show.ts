type Box<T> = { v: T; n: Int };
const keep = (v: Box<boolean>): Box<boolean> => v;
const all = Do(function* () {
  const a = keep({ v: false, n: 0 });
  const b = keep({ v: true, n: 0 });
  const c = keep({ v: true, n: 2 });
  yield* print(show(list<Box<boolean>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Box<boolean>>(a, b, c)));
  yield* print(show(some<Box<boolean>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
