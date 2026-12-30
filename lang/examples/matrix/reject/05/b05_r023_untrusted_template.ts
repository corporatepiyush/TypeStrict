// expect: a template takes text, numbers, booleans and what has `.show()`, not `Untrusted`
export const main: Main = print(`${untrustedOf(noBytes)}`);
