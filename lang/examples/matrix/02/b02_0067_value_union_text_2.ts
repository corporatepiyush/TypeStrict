type Dir = "north" | "south" | "east" | "west";
const turn = (d: Dir): Dir => match(d).case("north", (_) => turnTo("east")).case("east", (_) => turnTo("south")).case("south", (_) => turnTo("west")).case("west", (_) => turnTo("north")).end();
const turnTo = (d: Dir): Dir => d;
export const main: Main = Do(function* () {
const ds = list<Dir>("south", "north", "west", "north");
  yield* print(show(ds.map(turn)));
  yield* print(show(ds.sorted()));
  yield* print(show(ds.unique()));
  return yield* print(ds.count((d) => d === "north"));
});
