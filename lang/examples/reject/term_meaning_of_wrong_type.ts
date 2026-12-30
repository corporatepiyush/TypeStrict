// expect: expected `Int`, but this is `boolean`
type Terms<F extends Kind> = {
  lit: (n: Int) => Apply<F, Int>;
  add: (a: Apply<F, Int>, b: Apply<F, Int>) => Apply<F, Int>;
  less: (a: Apply<F, Int>, b: Apply<F, Int>) => Apply<F, boolean>;
  when: (c: Apply<F, boolean>, yes: Apply<F, Int>, no: Apply<F, Int>) => Apply<F, Int>;
};
export const evaluate: Terms<IdKind> = { lit: (n) => n, add: (a, b) => a < b, less: (a, b) => a < b, when: (c, y, n) => c ? y : n };
