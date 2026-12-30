// A double cast forges the class. The #field makes it fail loudly when read.
class Positive {
  readonly #n: number;
  private constructor(n: number) { this.#n = n; }
  static make(n: number) { return n > 0 ? new Positive(n) : undefined; }
  get value() { return this.#n; }
}
const forged = 0 as unknown as Positive;
console.log("compiled and ran up to here");
try { console.log(Object.create(Positive.prototype).value, forged); } catch (e) { console.log("threw", (e as Error).name); }
export {};
