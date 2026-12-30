// Errors of two unions together keep their tags, and an erased error type parameter and a
// `fail` inside a branch compile: each was broken until a whole server was written.
type Bad = { tag: "bad"; why: string };
const lift = <T, E>(result: Result<T, E>): IO<T, E> => match(result, { ok: (r) => pure(r.value), err: (r) => fail(r.error) });
const check = (n: Int): IO<Int, Bad | SocketError> => pure(n).andThen((v): IO<Int, Bad | SocketError> =>
  v < 0 ? fail<SocketError>({ tag: "closed" })
  : v === 0 ? fail<Bad>({ tag: "bad", why: "zero" })
  : pure(v));
const describe = (n: Int): IO<Unit, never, "console"> => check(n).attempt().andThen((r) => print(match(r, {
  ok: (o) => o.value.show(),
  err: (e) => e.error.tag === "bad" ? "bad" : e.error.tag,
})));
export const main: Main = describe(1).andThen(() => describe(0)).andThen(() => describe(-1))
  .andThen(() => lift(ok<Int, Bad>(5)).recover((_) => pure(0)))
  .andThen((v) => print(v.show()));
