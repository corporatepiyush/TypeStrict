// expect: outside data has no fields until a schema has read it: `schema<T>().decode(input)`
export const main: Main = get("u").map((body) => body.port).andThen(() => print("x")).recover(() => print("y"));
