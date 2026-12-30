// A secret is masked where the runtime writes data by itself: in the line about a task nobody
// joined. A program's own `show` of one is refused while compiling, through generics too.
import { secret } from "std/secrets";
export const main: Main = scoped((s) => s.fork(fail(list(secret("pw-leaked")))).andThen((_) => sleep(10)))
  .andThen((_) => print("done"))
  .recover((_) => print("never"));
