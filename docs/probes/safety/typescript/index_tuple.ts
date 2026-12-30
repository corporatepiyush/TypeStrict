// Tuples carry their length: a constant index past the end is an error.
const xs: [number] = [1];
const y: number = xs[1];
export { y };
