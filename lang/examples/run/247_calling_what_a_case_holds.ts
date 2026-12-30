// A function held by an `Option`, a `Result` or one case of a union is called where it stands.
type Act = { tag: "run"; f: (n: Int) => Int } | { tag: "no"; why: string };
const add = (n: Int): Int => n + 1;
const a: Option<(n: Int) => Int> = some(add);
const r: Result<(n: Int) => Int, string> = ok(add);
const act = (): Act => ({ tag: "run", f: add });

export const main: Main = print(
  match(a, { some: (k) => k.value(1), none: () => 0 }),
  match(r, { ok: (k) => k.value(2), err: (_) => 0 }),
  match(act(), { run: (p) => p.f(3), no: (_) => 0 }),
);
