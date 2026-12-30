// expect: only data can be shown
import { secret } from "std/secrets";
const login = { user: "a", password: secret("p") };
export const main: Main = print(show(login));
