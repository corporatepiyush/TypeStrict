// An interner: each distinct string gets a small number, and the number gives it back.
import { word } from "./lib/words";
import { mix } from "./lib/drive";
type Interner = { ids: Dict<string, Int>; names: List<string> };
type Got = { table: Interner; id: Int };
const intern = (t: Interner, s: string): Got => match(t.ids.get(s), {
  some: (id) => ({ table: t, id: id.value }),
  none: () => {
    const id = t.names.len();
    return { table: { ids: t.ids.set(s, id), names: t.names.append(s) }, id: id };
  },
});
type Run = { table: Interner; hash: Int };
const step = (run: Run, i: Int): Run => {
  const got = intern(run.table, word(i * i % 20011));
  return i < 200000 ? step({ table: got.table, hash: mix(run.hash, got.id) }, i + 1) : run;
};
const run = (): string => {
  const done = step({ table: { ids: dict<string, Int>(), names: list<string>() }, hash: 0 }, 0);
  const names = done.table.names;
  const back = names.fold(0, (h, s) => mix(h, s.length()));
  return `${names.len().show()} ${done.hash.show()} ${back.show()} ${names.at(100)}`;
};
export const main: Main = run();
