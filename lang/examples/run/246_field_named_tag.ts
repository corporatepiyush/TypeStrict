// `tag` tells the cases of a union apart only where its value is a constant of the type: a plain
// record may have a field of that name, of any type.
type W = { tag: string; n: Int };
type K = { tag: Int; on: boolean };
type U = { tag: "a"; n: Int } | { tag: "b"; w: W };
const s = schema<W>();
const bump = (w: W): W => ({ ...w, n: w.n + 1 });
const retag = (w: W, t: string): W => field(w, (x) => x.tag).set(t);
const u = (x: U): string => match(x, { a: (p) => p.n.show(), b: (q) => q.w.tag });
export const main: Main = print(
  show(bump({ tag: "a", n: 1 })),
  retag({ tag: "a", n: 1 }, "z").tag,
  s.encode({ tag: "q", n: 2 }),
  show(s.decode(untrustedOf(utf8("{\"tag\":\"r\",\"n\":3}")))),
  { tag: 4, on: true }.tag,
  show(list<K>({ tag: 5, on: false }).map((k) => k.tag + 1)),
  u({ tag: "b", w: { tag: "in", n: 0 } }),
  u({ tag: "a", n: 9 }),
);
