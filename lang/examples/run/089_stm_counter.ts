const increment = (counter: Ref<Int>): IO<Unit, never, "task"> => atomically(counter.update((v) => v + 1));
export const main: Main = atomically(ref(0)).andThen((counter) =>
    parallel(range(0, 500), () => increment(counter)).andThen(() => atomically(counter.read())))
  .andThen((total) => print(total.show()));
