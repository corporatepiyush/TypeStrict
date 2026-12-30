// expect: expected `string`, but this is `AccountId`
import { open, type AccountId } from "./lib/account";
const raw = (a: AccountId): string => a;
export const main: Main = print(open("abc").map(raw).orElse("-"));
