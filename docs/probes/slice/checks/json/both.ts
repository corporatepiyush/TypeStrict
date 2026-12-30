// Redeclaring both forms closes it.
export {};
declare global {
  interface JSON {
    parse(text: string): unknown;
    parse(text: string, reviver: (this: unknown, key: string, value: unknown) => unknown): unknown;
  }
}
type Config = { port: number };
const c: Config = JSON.parse("{}", (_k, v) => v);
console.log(c);
