type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Tree): Tree => v;
const sc = schema<Tree>();
const scl = schema<List<Tree>>();
const back = (s: string): Result<Tree, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<Tree>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep({ v: 1, kids: list<Tree>({ v: 8, kids: list<Tree>() }) });
  const b = keep({ v: 6, kids: list<Tree>({ v: 3, kids: list<Tree>() }, { v: 6, kids: list<Tree>({ v: 3, kids: list<Tree>() }, { v: 9, kids: list<Tree>() }) }) });
  const c = keep({ v: 1, kids: list<Tree>({ v: 8, kids: list<Tree>() }) });
  yield* print(show(list<Tree>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<Tree>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<Tree>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
