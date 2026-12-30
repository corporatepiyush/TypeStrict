const base = dict<Int, string>().set(3, "c").set(1, "a").set(2, "b");
const changed = base.remove(2).set(1, "A");
const dump = (d: Dict<Int, string>): string => join(d.keys().map((k) => k.show() + d.get(k).orElse("?")), ",");
export const main: Main = print(dump(base), dump(changed), dump(base.remove(9)));
