// expect: `safe` promises to finish, but the field `run` holds a function that cannot be checked
type Ops = { run: (n: Int) => Int };
const spin = (n: Int): Int => spin(n + 1);
const ops: Ops = { run: spin };
const safe = (n: Int): Total<Int> => ops.run(n);
export const main: Main = print(safe(1).show());
