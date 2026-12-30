// Concurrent transfers in transactions; each approval token is spent exactly once.
type Accounts = { alice: Ref<Int>; bob: Ref<Int> };
type Approval = { amount: Int };

const open = (): STM<Accounts> =>
  ref(1000).andThen((alice) => ref(1000).andThen((bob) => done({ alice: alice, bob: bob })));

const move = (from: Ref<Int>, to: Ref<Int>, approval: Once<Approval>): STM<Unit> => {
  const { amount } = approval.take();
  return from.read().andThen((have) => have < amount ? done(unit) : from.write(have - amount).andThen(() => to.update((n) => n + amount)));
};

const round = (a: Accounts, i: Int): IO<Unit, never, "task"> =>
  i % 2 === 0
    ? atomically(move(a.alice, a.bob, once({ amount: i % 5 })))
    : atomically(move(a.bob, a.alice, once({ amount: i % 5 })));

const total = (a: Accounts): STM<string> =>
  a.alice.read().andThen((x) => a.bob.read().andThen((y) => done(`${x.show()} + ${y.show()} = ${(x + y).show()}`)));

export const main: Main = atomically(open()).andThen((accounts) =>
  parallel(range(0, 200), (i) => round(accounts, i))
    .andThen(() => atomically(total(accounts))))
  .andThen((line) => print(line));
