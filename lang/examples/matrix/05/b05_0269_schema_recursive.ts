type Tree = { v: Int; kids: List<Tree> };
const sc = schema<Tree>();
const total = (t: Tree): Int => t.kids.fold(t.v, (a, k) => a + total(k));
const read = (s: string): Result<Tree, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(match(read("{\"v\":1,\"kids\":[{\"v\":2,\"kids\":[]},{\"v\":3,\"kids\":[{\"v\":4,\"kids\":[]}]}]}"), { ok: (r) => total(r.value), err: (_) => -1 }));
  yield* print(show(read("{\"v\":1,\"kids\":[{\"v\":2}]}")));
  return yield* print(sc.encode({ v: 1, kids: list({ v: 2, kids: list<Tree>() }) }));
});
