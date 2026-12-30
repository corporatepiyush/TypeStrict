// Units of measure as a dimension algebra: a unit is a map from base unit to exponent, so
// metres per second times seconds is metres, and it does not matter in which order.
// Imported by name: `import { ... } from "std/units"`.
declare module "std/units" {
  const unitBrand: unique symbol;
  interface Quantity<in out D extends object> extends Inert {
    readonly [unitBrand]: (unit: D) => D;
    add(other: Quantity<D>): Quantity<D>;
    sub(other: Quantity<D>): Quantity<D>;
    scale(factor: number): Quantity<D>;
    times<E extends object>(other: Quantity<E>): Quantity<UnitTimes<D, E>>;
    per<E extends object>(other: Quantity<E>): Quantity<UnitTimes<D, UnitInverse<E>>>;
    lt(other: Quantity<D>): boolean;
    value(): number;
  }
  function quantity<U extends string>(unit: U & LiteralText<U>, value: number): Quantity<{ readonly [K in U]: 1 }>;
  // A quantity without a dimension is a plain number again.
  function ratio(value: Quantity<{}>): number;


  // Small signed integers, built from tuples.
  type DimTally<N extends number, T extends 0[] = []> = T["length"] extends N ? T : DimTally<N, [...T, 0]>;
  type DimNegative<N extends number> = `${N}` extends `-${string}` ? true : false;
  type DimMagnitude<N extends number> = `${N}` extends `-${infer P extends number}` ? P : N;
  type DimNegate<N extends number> = N extends 0 ? 0
    : `${N}` extends `-${infer P extends number}` ? P
    : `-${N}` extends `${infer M extends number}` ? M : never;
  type DimDifference<P extends number, N extends number> =
    DimTally<P> extends [...DimTally<N>, ...infer R] ? R["length"] & number
    : DimTally<N> extends [...DimTally<P>, ...infer R] ? DimNegate<R["length"] & number> : never;
  type DimSum<A extends number, B extends number> =
    DimNegative<A> extends true
      ? DimNegative<B> extends true ? DimNegate<[...DimTally<DimMagnitude<A>>, ...DimTally<DimMagnitude<B>>]["length"] & number> : DimDifference<B, DimMagnitude<A>>
      : DimNegative<B> extends true ? DimDifference<A, DimMagnitude<B>> : [...DimTally<A>, ...DimTally<B>]["length"] & number;

  type DimPower<D, K> = K extends keyof D ? D[K] & number : 0;
  type UnitTimes<A, B> = {
    readonly [K in keyof A | keyof B as DimSum<DimPower<A, K>, DimPower<B, K>> extends 0 ? never : K]: DimSum<DimPower<A, K>, DimPower<B, K>>;
  };
  type UnitInverse<D> = { readonly [K in keyof D]: DimNegate<D[K] & number> };
}
