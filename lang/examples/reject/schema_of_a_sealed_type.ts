// expect: a schema needs records
type Id = Abstract<string, "Id">;
export const x = schema<{ id: Id }>();
export const main: Main = "x";
