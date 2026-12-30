// Unsound by design: array covariance.
class Animal { name = "a"; }
class Dog extends Animal { bark() { return "woof"; } }
class Cat extends Animal { purr() { return "prr"; } }
const dogs: Dog[] = [];
const animals: Animal[] = dogs;
animals.push(new Cat());
console.log(dogs[0]?.bark());
export {};
