type Un = { tag: "str"; s: string } | { tag: "nil" };
const a: Un = { tag: "str", s: "x" };
const b: Un = { tag: "nil" };
export const main: Main = print(show(list<Un>(b, a).sorted()), show(list<Option<Un>>(some(b), some(a)).sorted()), show(list<Result<Int, Un>>(err(b), err(a)).sorted()));
