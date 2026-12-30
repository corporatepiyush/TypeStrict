type Token = { id: Int };
const spend = (t: Once<Token>): Int => t.take().id;
const pick = (flag: boolean, t: Once<Token>): Int => flag ? spend(t) : t.take().id + 1;
const made = (): Int => {
  const t = once<Token>({ id: 5 });
  return pick(true, t);
};
export const main: Main = print(made().show(), spend(once({ id: 9 })).show());
