// expect: `t` must be used exactly once, and is used 2 times
type Ticket = Once<string>;
const redeem = (t: Ticket): string => t.take();
const twice = (word: string): string => {
  const t: Ticket = once(word);
  return redeem(t) + redeem(t);
};
export const main: Main = print(twice("x"));
