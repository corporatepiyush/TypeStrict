// expect: a schema needs records, unions, lists, options, ranges and plain values only
type Id = Abstract<string, "Id">;
const id = newtype<string, "Id">("Id");
const s = schema<Id>();
export const main: Main = print(show(s.decode(untrustedOf(noBytes))), id.unwrap(id.wrap("a")));
