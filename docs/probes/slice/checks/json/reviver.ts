// The same override does not cover the two-argument form.
export {};
declare global { interface JSON { parse(text: string): unknown } }
type Config = { port: number };
const c: Config = JSON.parse("{}", (_k, v) => v);
console.log(c);
