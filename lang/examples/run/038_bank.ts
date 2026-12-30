type Command = { tag: "deposit"; amount: Int } | { tag: "withdraw"; amount: Int };
type Account = { balance: Int; refused: Int };
const apply = (a: Account, c: Command): Account => match(c, {
  deposit: (d) => ({ balance: a.balance + d.amount, refused: a.refused }),
  withdraw: (w) => a.balance < w.amount ? { balance: a.balance, refused: a.refused + 1 } : { balance: a.balance - w.amount, refused: a.refused },
});
const commands = list<Command>({ tag: "deposit", amount: 100 }, { tag: "withdraw", amount: 30 }, { tag: "withdraw", amount: 100 }, { tag: "deposit", amount: 5 });
const end = commands.fold<Account>({ balance: 0, refused: 0 }, apply);
export const main: Main = print(end.balance.show(), end.refused.show());
