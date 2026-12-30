// expect: expected `"a"`, but this is `Abstract<string, "Id">`
type Id = Abstract<string, "Id">;
const id = newtype<string, "Id">("Id");
export const main: Main = print(id.wrap("a") === "a");
