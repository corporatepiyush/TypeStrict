export const main: Main = Do(function* () {
const chans = yield* forEach(range(0, 3), (_) => channel<Int>(1));
yield* forEach(chans.drop(1).take(1), (c) => c.send(11).recover((_) => pure(unit))).map((u) => ignore(u.len()));
const first = yield* select(chans, (v, k) => pure(`${k}:${show(v)}`));
const one = yield* channel<Int>(0);
yield* one.close();
const closed = yield* select(list(one), (v, _) => pure(show(v)));
  yield* print(first);
  return yield* print(closed);
});
