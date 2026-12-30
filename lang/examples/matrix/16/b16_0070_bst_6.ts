type Tree = { key: Int; left: Option<Tree>; right: Option<Tree> };
const leaf = (key: Int): Tree => ({ key, left: none(), right: none() });
const insert = (node: Option<Tree>, key: Int): Tree => match(node, {
  none: () => leaf(key),
  some: (s) => key < s.value.key ? { ...s.value, left: some(insert(s.value.left, key)) }
    : key > s.value.key ? { ...s.value, right: some(insert(s.value.right, key)) }
    : s.value,
});
const walk = (node: Option<Tree>): List<Int> => match(node, { none: () => list<Int>(), some: (s) => walk(s.value.left).concat(list(s.value.key)).concat(walk(s.value.right)) });
const height = (node: Option<Tree>): Int => match(node, { none: () => 0, some: (s) => 1 + height(s.value.left).max(height(s.value.right)) });
const has = (node: Option<Tree>, key: Int): boolean => match(node, { none: () => false, some: (s) => key === s.value.key ? true : has(key < s.value.key ? s.value.left : s.value.right, key) });
const keys = list<Int>(24, -44, -49, -4, -25, 44, 3, 46, -14, 15, -11, 17, 41);
const all = Do(function* () {
  const tree = keys.fold(none<Tree>(), (t, k) => some(insert(t, k)));
  yield* print(show(walk(tree)));
  yield* print(height(tree));
  yield* print(show(list<Int>(-25, -3, 25, -22, 16, 24, -44).map((k) => has(tree, k))));
  return yield* print(walk(tree) === keys.unique(), tree === keys.fold(none<Tree>(), (t, k) => some(insert(t, k))));
});
export const main: Main = all;
