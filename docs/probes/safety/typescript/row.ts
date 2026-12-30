// Row polymorphism: any record that has the field, keeping the others.
function greet<R extends { name: string }>(r: R): R { return r; }
const a: number = greet({ name: "ada", age: 36 }).age;
const noName = { age: 36 };
greet(noName);
export { a };
