// A sealed type: outside this file an `AccountId` can only be made by `open` and only read
// by `show`, so every one in the program has passed the check here.
export type AccountId = Abstract<string, "AccountId">;
const id = newtype<string, "AccountId">("AccountId");
const minimum = 3;

export const open = (text: string): Option<AccountId> =>
  text.length() < minimum ? none<AccountId>() : some(id.wrap(text.toUpperCase()));
export const show = (account: AccountId): string => `#${id.unwrap(account)}`;
export const byName: Ord<AccountId> = id.order(textOrd);
