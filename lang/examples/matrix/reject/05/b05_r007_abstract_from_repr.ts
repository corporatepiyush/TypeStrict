// expect: expected `Id`, but this is `string`
type Id = Abstract<string, "Id">;
const id = newtype<string, "Id">("Id");
const f = (i: Id): string => id.unwrap(i);
export const main: Main = print(f("raw"));
