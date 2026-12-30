// expect: a number cannot stand for `UserId`
type UserId = Abstract<Int, "UserId">;
const show_ = (id: UserId): string => "x";
export const main: Main = print(show_(7));
