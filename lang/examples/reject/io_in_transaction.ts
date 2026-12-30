// expect: an `IO` effect cannot run inside a transaction: a transaction may be retried
export const t = atomically(ref(0).andThen(() => print("inside")));
