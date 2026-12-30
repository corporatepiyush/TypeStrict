// A skip list in flat arrays: each node has a key and a next pointer per level. A node's
// height comes from its key, so runs are repeatable.
const levels = 12;
const room: Natural = 5200;
type Skip = { key: List<Int>; next_: List<Int>; used: Int; free: List<Int> };
const none_ = -1;
const link = (s: List<Int>, node: Int, level: Int): Int => s.at(node * levels + level);

const height = (key: Int): Int => grow(((key + 1) * 2654435761).shiftRight(16), 1);
const grow = (bits: Int, h: Int): Int => bits.and(3) === 0 && h < levels ? grow(bits.shiftRight(2), h + 1) : h;

// the node on `level` after which `key` belongs, starting from `node`
const before = (s: Skip, node: Int, level: Int, key: Int): Int => {
  const after = link(s.next_, node, level);
  return after !== none_ && s.key.at(after) < key ? before(s, after, level, key) : node;
};
// for every level, the node that comes before `key`
const path = (s: Skip, node: Int, level: Int, key: Int, found: List<Int>): List<Int> => {
  const here = before(s, node, level, key);
  const out = found.append(here);
  return level <= 0 ? out.reverse() : path(s, here, level - 1, key, out);
};
const predecessors = (s: Skip, key: Int): List<Int> => path(s, 0, levels - 1, key, list<Int>());
const following = (s: Skip, preds: List<Int>): Int => link(s.next_, preds.get(0).orElse(0), 0);
const has = (s: Skip, key: Int): boolean => {
  const after = following(s, predecessors(s, key));
  return after !== none_ && s.key.at(after) === key;
};

const splice = (next_: List<Int>, preds: List<Int>, node: Int, level: Int, h: Int): List<Int> => {
  const before_ = preds.get(level).orElse(0) * levels + level;
  return level < h
    ? splice(next_.set(node * levels + level, next_.at(before_)).set(before_, node), preds, node, level + 1, h)
    : next_;
};
const insert = (s: Skip, key: Int): Skip => {
  const preds = predecessors(s, key);
  const after = following(s, preds);
  const already = after !== none_ && s.key.at(after) === key;
  return already ? s : add(s, preds, key);
};
const add = (s: Skip, preds: List<Int>, key: Int): Skip => {
  const reuse = s.free.len() > 0;
  const node = reuse ? s.free.last().orElse(0) : s.used;
  const free = reuse ? s.free.dropLast() : s.free;
  const h = height(key);
  return { key: s.key.set(node, key), next_: splice(clear(s.next_, node, 0), preds, node, 0, h), used: reuse ? s.used : s.used + 1, free: free };
};
const clear = (next_: List<Int>, node: Int, level: Int): List<Int> =>
  level < levels ? clear(next_.set(node * levels + level, none_), node, level + 1) : next_;

const unlink = (next_: List<Int>, preds: List<Int>, node: Int, level: Int): List<Int> => {
  const before_ = preds.get(level).orElse(0) * levels + level;
  const linked = next_.at(before_) === node;
  return level < levels && linked
    ? unlink(next_.set(before_, next_.at(node * levels + level)), preds, node, level + 1)
    : next_;
};
const remove = (s: Skip, key: Int): Skip => {
  const preds = predecessors(s, key);
  const after = following(s, preds);
  const there = after !== none_ && s.key.at(after) === key;
  return there ? { key: s.key, next_: unlink(s.next_, preds, after, 0), used: s.used, free: s.free.append(after) } : s;
};

const keys = (s: Skip, node: Int, out: List<Int>): List<Int> => {
  const after = link(s.next_, node, 0);
  return after === none_ ? out : keys(s, after, out.append(s.key.at(after)));
};
// every level is in order, and holds only nodes of the level below
const ordered = (s: Skip, node: Int, level: Int, last: Int): boolean => {
  const after = link(s.next_, node, level);
  return after === none_ || (last < s.key.at(after) && level < height(s.key.at(after)) && ordered(s, after, level, s.key.at(after)));
};

// An array cannot be shared between two versions, so the two halves of the run each get one.
const fresh_ = (): Skip => ({
  key: filled(room, 0),
  next_: filled(62400, -1),
  used: 1,
  free: list<Int>(),
});
const run = (s: Skip, seed: Int, i: Int, n: Int): { list_: Skip; seed: Int } => {
  const after = (seed * 1103515245 + 12345) % 2147483648;
  const key = after.shiftRight(8) % 5003;
  const removing = after.shiftRight(3) % 3 === 0;
  return i < n ? run(removing ? remove(s, key) : insert(s, key), after, i + 1, n) : { list_: s, seed: seed };
};
const report = (s: Skip): string => {
  const all = keys(s, 0, list<Int>());
  const hits = range(0, 5003).map((k) => k % 7 === 0 && has(s, k) ? 1 : 0);
  const sound = range(0, levels).all((level) => ordered(s, 0, level, -1));
  const hash = all.fold(0, (h, k) => (h * 131 + k) % 1000000007);
  return `size=${all.len().show()} hash=${hash.show()} min=${all.get(0).orElse(-1).show()} max=${all.last().orElse(-1).show()} hits=${hits.sum().show()} sound=${text(sound)}`;
};
const twoRuns = (): string => {
  const half = run(fresh_(), 1, 0, 30000);
  const first = report(half.list_);
  const all = run(half.list_, half.seed, 0, 30000);
  return `${first}\n${report(all.list_)}`;
};
export const main: Main = twoRuns();
