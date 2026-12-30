type Status = { tag: "new" } | { tag: "paid"; amount: Int } | { tag: "shipped"; tracking: string };
type Event = { tag: "pay"; amount: Int } | { tag: "ship"; tracking: string };
type Refused = { tag: "refused"; why: string };
const apply = (s: Status, e: Event): Result<Status, Refused> => match(e, {
  pay: (p) => match(s, { new: () => ok<Status>({ tag: "paid", amount: p.amount }), paid: () => err<Refused>({ tag: "refused", why: "paid twice" }), shipped: () => err<Refused>({ tag: "refused", why: "already shipped" }) }),
  ship: (x) => match(s, { new: () => err<Refused>({ tag: "refused", why: "not paid" }), paid: () => ok<Status>({ tag: "shipped", tracking: x.tracking }), shipped: () => err<Refused>({ tag: "refused", why: "already shipped" }) }),
});
const describe = (s: Status): string => match(s, { new: () => "new", paid: (p) => "paid " + p.amount.show(), shipped: (x) => "shipped " + x.tracking });
const run = (events: List<Event>): string => {
  const start: Status = { tag: "new" };
  const end = events.fold(ok<Status, Refused>(start), (acc, e) => acc.andThen((s) => apply(s, e)));
  return match(end, { ok: (o) => describe(o.value), err: (f) => match(f.error, { refused: (r) => "refused: " + r.why }) });
};
const scripts = list(list<Event>({ tag: "pay", amount: 30 }, { tag: "ship", tracking: "Z9" }), list<Event>({ tag: "ship", tracking: "Z9" }), list<Event>({ tag: "pay", amount: 1 }, { tag: "pay", amount: 2 }));
export const main: Main = writing("orders.log", (f) => f.write(join(scripts.map(run), "\n")))
  .andThen(() => reading("orders.log", (f) => f.readText()))
  .andThen((log) => print(log.replace("\n", " | ")))
  .recover(() => print("file error"));
