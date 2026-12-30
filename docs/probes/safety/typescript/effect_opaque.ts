// Best shot: opaque IO and STM types. Private fields make them distinct.
class IO<A> {
  readonly #run: () => A;
  constructor(run: () => A) { this.#run = run; }
  run(): A { return this.#run(); }
}
class STM<A> {
  readonly #tx: () => A;
  constructor(tx: () => A) { this.#tx = tx; }
  commit(): A { return this.#tx(); }
}
const atomically = <A>(tx: STM<A>): IO<A> => new IO(() => tx.commit());
atomically(new IO(() => console.log("launch")));
export {};
