// a file of tests alone runs them, however it is run
import { test, testing, expect, truth, every } from "std/testing";

type Shape = { tag: "square"; side: Int } | { tag: "dot" };

const area = (shape: Shape): Int => match(shape, { square: (s) => s.side * s.side, dot: () => 0 });
const doubled = (xs: List<Int>): List<Int> => xs.map((x) => x * 2);

export const areas = test("a square has the area of its side", () => expect(area({ tag: "square", side: 3 }), 9));
export const lists = test("lists compare by value", () => expect(doubled(list(1, 2)), list(2, 4)));
export const shapes = test("and so do records and sums", () =>
  expect(list<Shape>({ tag: "square", side: 2 }, { tag: "dot" }), list<Shape>({ tag: "square", side: 2 }, { tag: "dot" })));
export const several = test("several at once", () => every(truth(area({ tag: "dot" }) === 0), expect(doubled(list<Int>()).len(), 0)));
export const effects = testing("a test may do something to find out", Do(function* () {
  yield* print("looking");
  return expect("a", "a");
}));
