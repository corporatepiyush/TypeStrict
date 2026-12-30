// The hole that remains: any plain function body, including one inside STM, may do I/O.
class STM<A> {
  readonly #tx: () => A;
  constructor(tx: () => A) { this.#tx = tx; }
  commit(): A { return this.#tx(); }
}
new STM(() => { console.log("I/O inside an opaque STM"); return 1; }).commit();
export {};
