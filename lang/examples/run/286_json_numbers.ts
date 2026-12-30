// The JSON library reads numbers by JSON's grammar, not by what a float reader would take.
import { parse, write } from "../../lib/json";
const seen = (text: string): string => match(parse(utf8(text)), { ok: (v) => write(v.value), err: (_) => "no" });
export const main: Main = print(
  seen("0"), seen("-0.5e+2"), seen("10"), seen("[1,2.25,-3]"),
  seen("+1"), seen("01"), seen("1."), seen(".5"), seen("-"), seen("1e"), seen("[-01]"),
);
