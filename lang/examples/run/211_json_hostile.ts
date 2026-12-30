// The JSON library on input meant to break it: very deep, very long, and control characters.
import { parse, quoted, write } from "../../lib/json";
const deep = (n: Int): string => join(range(0, n).map((i) => "["), "") + join(range(0, n).map((i) => "]"), "");
const long = (n: Int): string => `{"x":[${join(range(0, n).map((i) => "1"), ",")}]}`;
const read = (text: string): string => match(parse(utf8(text)), {
  ok: (o) => `read, ${write(o.value).length()} characters`,
  err: (e) => `${e.error.what} at ${e.error.at}`,
});
export const main: Main = print(
  read(deep(500)),
  read(deep(1000000)),
  read(long(1000000)),
  quoted("a\u0001b\n\"c\"\\d\u001f é"),
  read(quoted("a\u0001b\u0000")),
);
