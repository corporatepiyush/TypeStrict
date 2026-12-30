const held_ = <T>(x: T): T => x;
type R = { id: Int; name: string; on: boolean; score: number };
export const main: Main = Do(function* () {
const r: R = { name: "Q\"q", id: -514, score: 2.5, on: false };
  yield* print(show(r));
  yield* print(r.id);
  yield* print(r.name);
  yield* print(show({ ...r, id: r.id + 1 }));
  yield* print(show({ ...r, name: "z", on: !r.on }));
  yield* print(r === held_({ ...r }));
  yield* print(r === held_({ ...r, score: r.score + 1.0 }));
  yield* print(r !== held_({ ...r, id: 0 }));
  return yield* print(show(r));
});
