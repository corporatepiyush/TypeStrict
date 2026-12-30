// A type parameter that only names effects needs no type argument, and no copy of the function.
const answer = <F extends Effect>(input: Result<Int, string>, then: (value: Int) => IO<string, never, F>): IO<string, never, F> =>
  match(input, { ok: (r) => then(r.value), err: (r) => pure(r.error) });
const use = (): IO<string, never, "clock"> => answer(ok<Int, string>(1), (v) => now().map((t) => v.show()));
export const main: Main = use().andThen((s) => print(s));
