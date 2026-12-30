type Failure = { tag: "failure"; why: string };
const risky = (n: Int): IO<string, Failure> => n === 0 ? fail<Failure>({ tag: "failure", why: "zero" }) : pure("fine " + n.show());
const report = (n: Int): IO<Unit, never, "console"> => risky(n).attempt().andThen((r) => match(r, {
  ok: (o) => print(o.value),
  err: (e) => match(e.error, { failure: (f) => print("failed:", f.why) }),
}));
export const main: Main = forEach(list(1, 0, 2), report).map(() => unit);
