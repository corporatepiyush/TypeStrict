const take = (stock: Ref<Int>): STM<Int> => stock.read().andThen((n) =>
  n === 0 ? retry<Int>() : stock.write(n - 1).map(() => n));
export const main: Main = atomically(ref(0)).andThen((stock) => scoped((scope) =>
    scope.fork(atomically(take(stock))).andThen((waiter) =>
      sleep(10).andThen(() => atomically(stock.write(5))).andThen(() => waiter.join()))))
  .andThen((got) => print("took item", got.show()));
