// expect: `id` is private to `./lib/account`: it is not exported
import { id } from "./lib/account";
export const main: Main = print(id.wrap("x").length().show());
