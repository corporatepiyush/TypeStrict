// Redeclaring JSON.parse: the one-argument call now returns `unknown`.
export {};
declare global { interface JSON { parse(text: string): unknown } }
type Config = { port: number };
const c: Config = JSON.parse("{}");
console.log(c);
