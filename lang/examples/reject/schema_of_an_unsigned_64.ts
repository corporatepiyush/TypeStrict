// expect: a schema needs records
type Split = { parts: Integer<"u64"> };
const splits = schema<Split>();
export const main: Main = print(splits.encode === splits.encode);
