// expect: `Apply<F, boolean>` is not `Apply<F, Int>`: inside a generic function the kind is not
type Terms<F extends Kind> = {
  lit: (n: Int) => Apply<F, Int>;
  add: (a: Apply<F, Int>, b: Apply<F, Int>) => Apply<F, Int>;
  less: (a: Apply<F, Int>, b: Apply<F, Int>) => Apply<F, boolean>;
  when: (c: Apply<F, boolean>, yes: Apply<F, Int>, no: Apply<F, Int>) => Apply<F, Int>;
};
export const bad = <F extends Kind>(t: Terms<F>): Apply<F, Int> => t.add(t.lit(1), t.less(t.lit(1), t.lit(2)));
