// expect: "Id" already names a newtype or service
type Id = Abstract<string, "Id">;
const id = newtype<string, "Id">("Id");
const other = newtype<string, "Id">("Id");
const f = (i: Id): string => id.unwrap(i);
export const main: Main = print(f(other.wrap("a")));
