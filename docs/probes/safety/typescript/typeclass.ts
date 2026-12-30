// Type class as an explicit dictionary: calling without an instance is an error.
interface Show<A> { show(a: A): string }
const num: Show<number> = { show: String };
function print<A>(d: Show<A>, a: A) { console.log(d.show(a)); }
print(num, "text");
export {};
