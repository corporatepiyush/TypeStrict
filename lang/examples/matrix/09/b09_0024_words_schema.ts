type Word = "zz" | "aa" | "mm";
const keep = (v: Word): Word => v;
const sc = schema<Word>();
const scl = schema<List<Word>>();
const back = (s: string): Result<Word, DecodeError> => sc.decode(untrustedOf(utf8(s)));
const backl = (s: string): Result<List<Word>, DecodeError> => scl.decode(untrustedOf(utf8(s)));
const all = Do(function* () {
  const a = keep("mm");
  const b = keep("aa");
  const c = keep("zz");
  yield* print(show(list<Word>(a, b, c)));
  yield* print(sc.encode(a));
  yield* print(scl.encode(list<Word>(a, b, c)));
  yield* print(show(back(sc.encode(a))));
  yield* print(show(backl(scl.encode(list<Word>(a, b, c)))));
  yield* print(match(back(sc.encode(b)), { ok: (r) => r.value === b, err: (_) => false }));
  return yield* print(match(back("{"), { ok: (_) => "ok", err: (e) => e.error.tag }));
});
export const main: Main = all;
