// Every line here would print something else if an update were done in place while the old
// value could still be seen. Stage two must copy in each of these.
type Box = { items: List<Int>; name: string };
type Two = { a: List<Int>; b: List<Int> };
type Held = { inner: Box };
type Shape = { tag: "some"; items: List<Int> } | { tag: "none" };

const show = (xs: List<Int>): string => join(xs.map((x) => x.show()), ",");
const fresh_ = (): List<Int> => range(0, 10);
const poke = (xs: List<Int>): List<Int> => xs.set(0, 99);
const same_ = (xs: List<Int>): List<Int> => xs;
const first = (xs: List<Int>): Int => xs.get(0).orElse(-1);

const alias = (): string => {
  const a = fresh_();
  const b = a;
  const c = a.set(0, 9);
  return `${show(b)} ${show(c)}`;
};
const through = (xs: List<Int>): string => {
  const changed = poke(xs);
  return `${first(xs).show()} ${first(changed).show()}`;
};
const inRecord = (): string => {
  const box: Box = { items: fresh_(), name: "x" };
  const other = box;
  const changed = box.items.set(1, 50);
  return `${show(other.items)} ${show(changed)}`;
};
const twice = (): string => {
  const xs = fresh_();
  const two: Two = { a: xs, b: xs };
  const changed = two.a.set(2, 70);
  return `${show(two.b)} ${show(changed)}`;
};
const nested = (): string => {
  const box: Box = { items: fresh_(), name: "y" };
  const held: Held = { inner: box };
  const changed = box.items.set(3, 30);
  return `${show(held.inner.items)} ${show(changed)}`;
};
const inList = (): string => {
  const xs = fresh_();
  const all = list(xs, xs);
  const changed = xs.set(0, 11);
  return `${all.map(show).get(1).orElse("")} ${show(changed)}`;
};
const captured = (): string => {
  const xs = fresh_();
  const read = (): Int => first(xs);
  const changed = xs.set(0, 12);
  return `${read().show()} ${first(changed).show()}`;
};
const keeper = (xs: List<Int>): (() => Int) => () => first(xs);
const capturedByCallee = (): string => {
  const xs = fresh_();
  const read = keeper(xs);
  const changed = xs.set(0, 13);
  return `${read().show()} ${first(changed).show()}`;
};
// each round keeps the list as it was
const history = (xs: List<Int>, seen: List<List<Int>>, i: Int): List<List<Int>> =>
  i < 4 ? history(xs.set(i, -1), seen.append(xs), i + 1) : seen;
// the previous value travels beside the next one
const beside = (xs: List<Int>, previous: List<Int>, i: Int): string =>
  i < 3 ? beside(xs.set(i, -7), xs, i + 1) : `${show(previous)} ${show(xs)}`;
const sharedPair = (one: List<Int>, two: List<Int>): string => {
  const changed = one.set(0, 21);
  return `${show(changed)} ${show(two)}`;
};
const samePlaceTwice = (): string => {
  const xs = fresh_();
  return sharedPair(xs, xs);
};
const returned = (): string => {
  const xs = fresh_();
  const ys = same_(xs);
  const zs = ys.set(0, 14);
  return `${show(xs)} ${show(zs)}`;
};
const oneSide = (b: boolean): string => {
  const xs = fresh_();
  const ys = b ? xs.set(0, 15) : xs;
  return `${show(xs)} ${show(ys)}`;
};
const views = (): string => {
  const xs = fresh_();
  const head = xs.take(3);
  const tail = xs.drop(7);
  const shorter = xs.dropLast();
  const changed = xs.set(0, 16).set(8, 17);
  return `${show(head)} ${show(tail)} ${show(shorter)} ${show(changed)}`;
};
const appended = (): string => {
  const xs = fresh_().append(10);
  const longer = xs.append(11);
  const changed = xs.set(0, 18);
  return `${show(longer)} ${show(changed)}`;
};
const wrap = (items: List<Int>): Shape => ({ tag: "some", items });
const variants = (): string => {
  const xs = fresh_();
  const held = wrap(xs);
  const changed = xs.set(0, 19);
  return `${match(held, { some: (s) => show(s.items), none: () => "" })} ${show(changed)}`;
};
const options = (): string => {
  const xs = fresh_();
  const held = some(xs);
  const changed = xs.set(0, 20);
  return `${held.map(show).orElse("")} ${show(changed)}`;
};
const dictionaries = (): string => {
  const xs = fresh_();
  const d = dict<Int, List<Int>>().set(1, xs);
  const changed = xs.set(0, 22);
  return `${d.get(1).map(show).orElse("")} ${show(changed)}`;
};
const readingItself = (): string => {
  const xs = fresh_();
  const changed = xs.update(0, (v) => v + xs.get(9).orElse(0));
  return `${show(xs)} ${show(changed)}`;
};
const folded = (): string => {
  const xs = fresh_();
  const sums = xs.fold(xs, (acc: List<Int>, x) => acc.set(x, first(xs) + x));
  return `${show(xs)} ${show(sums)}`;
};
const generic = <T>(xs: List<T>, v: T): List<T> => xs.set(0, v);
const viaGeneric = (): string => {
  const xs = fresh_();
  const ys = generic<Int>(xs, 23);
  return `${show(xs)} ${show(ys)}`;
};
const byName = (xs: List<Int>): string => {
  const apply = (f: (v: List<Int>) => List<Int>): List<Int> => f(xs);
  const ys = apply(poke);
  return `${show(xs)} ${show(ys)}`;
};
const table = range(0, 5);
const fromTable = (): string => {
  const changed = table.set(0, 24);
  return `${show(table)} ${show(changed)}`;
};
// a queue read from the front while its owner appends and pops
const drain = (stack: List<Int>, seen: List<Int>, i: Int): string => {
  const top = stack.last().orElse(0);
  const shorter = stack.dropLast();
  return i < 5 ? drain(shorter.append(top + 1).dropLast(), seen.append(top), i + 1) : `${show(seen)} ${show(stack)}`;
};

// one argument is only read, the other updated, and both are the same list
const readThenWrite = (kept_: List<Int>, written: List<Int>): string => {
  const changed = written.set(0, 31);
  return `${show(kept_)} ${show(changed)}`;
};
const sameTwiceSwapped = (): string => {
  const xs = fresh_();
  return readThenWrite(xs, xs);
};
const identity = <T>(v: T): T => v;
const boxThroughGeneric = (): string => {
  const box: Box = { items: fresh_(), name: "z" };
  const other = identity<Box>(box);
  const changed = box.items.set(0, 32);
  return `${show(other.items)} ${show(changed)}`;
};
const resultThroughGeneric = (): string => {
  const box: Box = { items: fresh_(), name: "w" };
  const other = identity<Box>(box);
  const changed = other.items.set(0, 33);
  return `${show(box.items)} ${show(changed)}`;
};
const operand = (): string => {
  const xs = fresh_();
  return readThenWrite(xs, poke(xs));
};
const growing = (xs: List<Int>, i: Int): List<Int> =>
  i < 3 ? growing(xs.insertAt(0, i).removeAt(1).insertAt(1, i).dropLast(), i + 1) : xs;

// one operand hands back the list itself while another updates it
const chosenBeside = (b: boolean): string => {
  const xs = fresh_();
  const ys = fresh_();
  return readThenWrite(b ? ys : xs, xs.update(3, (v) => v + 100));
};
// a list two records deep, read through the outer record after an update
type Inner = { items: List<Int> };
type Outer = { inner: Inner; n: Int };
const twoDeep = (): string => {
  const o: Outer = { inner: { items: fresh_() }, n: 0 };
  const changed = o.inner.items.set(0, 41);
  return `${show(o.inner.items)} ${show(changed)}`;
};
const innerTaken = (): string => {
  const o: Outer = { inner: { items: fresh_() }, n: 0 };
  const inner = o.inner;
  const changed = inner.items.set(0, 42);
  return `${show(o.inner.items)} ${show(changed)}`;
};
const handedOn = (): string => {
  const xs = fresh_();
  const ys = xs;
  const zs = ys.set(0, 43);
  return `${show(xs)} ${show(zs)}`;
};

// a step of a fold reads, keeps or changes what is around it
const lentRead = (): string => {
  const xs = fresh_();
  const out = range(0, 4).fold(xs, (acc: List<Int>, i) => acc.set(i, xs.at(i) + 100));
  return `${show(out)} ${show(xs)}`;
};
const lentKept = (): string => {
  const xs = fresh_();
  const held = range(0, 2).fold(list<List<Int>>(), (seen: List<List<Int>>, i) => seen.append(xs));
  const changed = xs.set(0, 44);
  return `${join(held.map(show), "|")} ${show(changed)}`;
};
const lentChanged = (): string => {
  const xs = fresh_();
  const each = range(0, 3).map((i) => xs.set(i, 45));
  return `${join(each.map(show), "|")} ${show(xs)}`;
};
const sameAsStart = (): string => {
  const xs = fresh_();
  const out = range(0, 3).fold(xs, (acc: List<Int>, i) => acc.set(i + 1, xs.at(i) + 1));
  return show(out);
};

export const main: Main = join(list(
  alias(), through(fresh_()), inRecord(), twice(), nested(), inList(), captured(), capturedByCallee(),
  join(history(fresh_(), list<List<Int>>(), 0).map(show), "|"), beside(fresh_(), fresh_(), 0),
  samePlaceTwice(), returned(), oneSide(true), oneSide(false), views(), appended(), variants(), options(),
  dictionaries(), readingItself(), folded(), viaGeneric(), byName(fresh_()), fromTable(), fromTable(),
  drain(fresh_(), list<Int>(), 0),
  lentRead(), lentKept(), lentChanged(), sameAsStart(), chosenBeside(true), chosenBeside(false), twoDeep(), innerTaken(), handedOn(),
  sameTwiceSwapped(), boxThroughGeneric(), resultThroughGeneric(), operand(),
  show(growing(list<Int>(5), 0)), show(growing(fresh_(), 0)),
), "\n");
