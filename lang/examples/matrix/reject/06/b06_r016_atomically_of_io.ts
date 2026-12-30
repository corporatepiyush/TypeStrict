// expect: an `IO` effect cannot run inside a transaction: a transaction may be retried
export const main: Main = Do(function* () {
yield* atomically(print(1));
return unit;
});
