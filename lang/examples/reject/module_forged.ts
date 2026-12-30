// expect: "AccountId" already names a newtype or service; a second definition could
import { show } from "./lib/account";
const mine = newtype<string, "AccountId">("AccountId");
export const main: Main = print(show(mine.wrap("x")));
