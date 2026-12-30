// Widening through an optional property changes a field's type.
const person = { name: "ada", age: "old" };
const named: { name: string } = person;
const aged: { name: string; age?: number } = named;
console.log("age is a", typeof aged.age);
export {};
