type Broken = { tag: "broken"; step: Int };
const failing: IO<Int, Broken> = fail<Broken>({ tag: "broken", step: 3 });
export const main: Main = scoped((scope) => scope.fork(failing).andThen((f) => f.join()))
  .andThen((n) => print(n.show()))
  .recover((e) => match(e, { broken: (b) => print("fiber failed at step", b.step.show()) }));
