type Low = { tag: "low"; code: Int };
type High = { tag: "high"; message: string };
const low: IO<Int, Low> = fail<Low>({ tag: "low", code: 7 });
const lifted: IO<Int, High> = low.mapError((e) => match(e, { low: (l) => ({ tag: "high", message: "code " + l.code.show() }) }));
export const main: Main = lifted.andThen((n) => print(n.show())).recover((e) => match(e, { high: (h) => print(h.message) }));
