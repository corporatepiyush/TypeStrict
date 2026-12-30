// A queue as two lists, and a module that uses another. Its `open` and `empty` do not clash
// with anyone's.
import * as Account from "./account";
import { type AccountId } from "./account";

export type Queue = { front: List<AccountId>; back: List<AccountId> };
export const empty: Queue = { front: list<AccountId>(), back: list<AccountId>() };
export const push = (q: Queue, item: AccountId): Queue => ({ ...q, back: q.back.append(item) });
export const names = (q: Queue): string => join(q.front.concat(q.back).map(Account.show), " ");
export const open = (texts: List<string>): Queue =>
  texts.fold(empty, (q, text) => match(Account.open(text), { some: (a) => push(q, a.value), none: () => q }));
