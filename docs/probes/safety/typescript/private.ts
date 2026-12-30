// Abstract values: only the checking function can construct one.
class Positive {
  readonly #n: number;
  private constructor(n: number) { this.#n = n; }
  static make(n: number): Positive | undefined { return n > 0 ? new Positive(n) : undefined; }
  get value() { return this.#n; }
}
new Positive(0);
export {};
