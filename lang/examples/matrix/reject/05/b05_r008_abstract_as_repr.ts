// expect: `Abstract<string, "Id">` has no `length`
type Id = Abstract<string, "Id">;
const id = newtype<string, "Id">("Id");
export const main: Main = print(id.wrap("a").length());
