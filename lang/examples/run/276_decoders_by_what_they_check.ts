// Two uses of one generic type that check differently are read by different decoders: ranges,
// checked names and listed texts are all held to, whichever was written first.
const Evens = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
type Even = Refined<Int, "Even">;
type Box<T> = { v: T };
type Choice<T> = { tag: "a"; v: T } | { tag: "b" };
const plain = schema<Box<Int>>();
const small = schema<Box<Between<1, 5>>>();
const even = schema<Box<Even>>();
const any = schema<Box<string>>();
const few = schema<Box<"a" | "b">>();
const open = schema<Choice<Int>>();
const shut = schema<Choice<Between<1, 5>>>();

const nine = untrustedOf(utf8(`{"v":9}`));
const word = untrustedOf(utf8(`{"v":"z"}`));
const tagged = untrustedOf(utf8(`{"tag":"a","v":9}`));
const said = <A>(r: Result<A, DecodeError>): string => match(r, { ok: (_) => "read", err: (_) => "refused" });
export const main: Main = print(
  said(plain.decode(nine)),
  said(small.decode(nine)),
  said(even.decode(nine)),
  said(any.decode(word)),
  said(few.decode(word)),
  said(open.decode(tagged)),
  said(shut.decode(tagged)),
  match(Evens.parse(4), { some: (_) => "even", none: () => "odd" }),
);
