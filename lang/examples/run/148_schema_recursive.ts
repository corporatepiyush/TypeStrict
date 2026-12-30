// A schema for a type that contains itself, which cannot be written by hand.
type Tree = { label: string; weight: Between<-10, 10>; kids: List<Tree> };
type Expr =
  | { tag: "lit"; value: Int }
  | { tag: "add"; left: Expr; right: Expr }
  | { tag: "neg"; inner: Expr };
const trees = schema<Tree>();
const exprs = schema<Expr>();
const weigh = (t: Tree): Int => t.kids.fold(t.weight + 0, (n, k) => n + weigh(k));
const run = (e: Expr): Int => match(e, {
  lit: (l) => l.value,
  add: (a) => run(a.left) + run(a.right),
  neg: (n) => (0) - run(n.inner),
});
const load = (path: string, body: string): IO<Untrusted, FileError, "fs"> => Do(function* () {
  yield* writing(path, (f) => f.write(body));
  return yield* reading(path, (f) => f.read());
});
export const main: Main = Do(function* () {
  const raw = yield* load("tree.json", '{"label":"a","weight":1,"kids":[{"label":"b","weight":-3,"kids":[]},{"label":"c","weight":9,"kids":[{"label":"d","weight":2,"kids":[]}]}]}');
  yield* print(match(trees.decode(raw), {
    ok: (t) => `${weigh(t.value).show()} ${trees.encode(t.value)}`,
    err: (_) => "bad tree",
  }));
  const sum = yield* load("expr.json", '{"tag":"add","left":{"tag":"lit","value":40},"right":{"tag":"neg","inner":{"tag":"lit","value":-2}}}');
  yield* print(match(exprs.decode(sum), {
    ok: (e) => `${run(e.value).show()} ${exprs.encode(e.value)}`,
    err: (_) => "bad expression",
  }));
  return unit;
}).recover((_) => print("file trouble"));
