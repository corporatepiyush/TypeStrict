// expect: cannot show its `A`
import { secret } from "std/secrets";
const outer = (): string => {
  const say = <A>(x: A): string => show(x);
  return say(secret("k"));
};
export const main: Main = print(outer());
