// A function typed as pure performs I/O.
const double: (n: number) => number = (n) => { console.log("side effect in a 'pure' function"); return n * 2; };
double(1);
export {};
