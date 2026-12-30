type RcBytes = { x: Bytes; k: Int };
const keep = (v: RcBytes): RcBytes => v;
const all = Do(function* () {
  const a = keep({ x: utf8("tab\t!"), k: 3 });
  const b = keep({ x: utf8("new\nline"), k: 3 });
  const c = keep({ x: utf8("é😀"), k: 1 });
  return yield* print(show(list<RcBytes>(a, b, c)));
});
export const main: Main = all;
