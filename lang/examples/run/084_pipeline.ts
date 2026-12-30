type Closed_ = { tag: "closed" };
const feed = (out: Channel<Int>, i: Int): IO<Unit, Closed_, "task"> => i <= 5 ? out.send(i).andThen(() => feed(out, i + 1)) : out.close();
const stage = (from: Channel<Int>, to: Channel<string>): IO<Unit, Closed_, "task"> => from.receive().andThen((v) => match(v, {
  some: (s) => to.send("#" + (s.value * s.value).show()).andThen(() => stage(from, to)),
  none: () => to.close(),
}));
const drain = (from: Channel<string>, seen: List<string>): IO<List<string>, never, "task"> => from.receive().andThen((v) => match(v, {
  some: (s) => drain(from, seen.append(s.value)),
  none: () => pure(seen),
}));
export const main: Main = Do(function* () {
  const numbers = yield* channel<Int>(2);
  const words = yield* channel<string>(2);
  const all = yield* scoped((scope) => Do(function* () {
    ignore(yield* scope.fork(feed(numbers, 1)));
    ignore(yield* scope.fork(stage(numbers, words)));
    return yield* drain(words, list<string>());
  }));
  return yield* print(join(all, " "));
});
