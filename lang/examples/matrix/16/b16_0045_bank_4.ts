type Move = { from: string; to: string; amount: Int };
type Refused = { tag: "same" } | { tag: "short"; who: string; by: Int };
type Book = Dict<string, Int>;
const apply = (book: Book, m: Move): Result<Book, Refused> => {
  const have = book.get(m.from).orElse(0);
  return m.from === m.to ? err({ tag: "same" })
    : have < m.amount ? err({ tag: "short", who: m.from, by: m.amount - have })
    : ok(book.set(m.from, have - m.amount).set(m.to, book.get(m.to).orElse(0) + m.amount));
};
const run = (cell: Ref<Book>, m: Move): STM<string> => Do(function* () {
  const book = yield* cell.read();
  return yield* match(apply(book, m), {
    ok: (next) => cell.write(next.value).map((_) => "ok"),
    err: (e) => done(match(e.error, { same: () => "same", short: (s) => `short ${s.who} ${s.by}` })),
  });
});
const all = Do(function* () {
  const cell = yield* atomically(ref(dict<string, Int>(textOrd).set("ann", 6).set("bob", 71)));
  const log = yield* forEach(list<Move>({ from: "bob", to: "bob", amount: 56 }, { from: "bob", to: "bob", amount: 142 }, { from: "bob", to: "bob", amount: 52 }, { from: "bob", to: "ann", amount: 57 }, { from: "bob", to: "ann", amount: 58 }, { from: "ann", to: "bob", amount: 68 }, { from: "ann", to: "ann", amount: 48 }, { from: "ann", to: "ann", amount: 125 }), (m) => atomically(run(cell, m)));
  const book = yield* atomically(cell.read());
  yield* print(join(log, "; "));
  yield* print(show(book));
  return yield* print(book.fold(0, (t, _k, v) => t + v));
});
export const main: Main = all;
