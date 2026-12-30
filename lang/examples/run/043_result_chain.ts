type Bad = { tag: "bad"; input: string };
const parse = (s: string): Result<Int, Bad> => match(s.parseInt(), { some: (v) => ok<Int>(v.value), none: () => err<Bad>({ tag: "bad", input: s }) });
const total = (a: string, b: string): Result<Int, Bad> => parse(a).andThen((x) => parse(b).map((y) => x + y));
const show = (r: Result<Int, Bad>): string => match(r, { ok: (o) => o.value.show(), err: (e) => match(e.error, { bad: (x) => "bad input " + x.input }) });
export const main: Main = print(show(total("40", "2")), "|", show(total("40", "two")), "|", show(total("x", "y").mapError((e) => e)));
