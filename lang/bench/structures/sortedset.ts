// A sorted set over the built-in ordered Dict.
import { SetOps, drive } from "./lib/drive";
type S = Dict<Int, Unit>;
const ops: SetOps<S> = {
  empty: dict<Int, Unit>(),
  insert: (s, k) => s.set(k, unit),
  remove: (s, k) => s.remove(k),
  has: (s, k) => s.get(k).map((_) => true).orElse(false),
  keys: (s) => s.keys(),
  sound: (s) => s.size() === s.keys().len(),
};
export const main: Main = drive<S>(ops);
