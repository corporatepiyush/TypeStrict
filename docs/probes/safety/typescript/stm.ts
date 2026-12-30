// An STM-style type keeps IO values out, but not plain calls that do IO.
type STM<A> = { readonly run: () => A };
const atomically = <A>(tx: STM<A>): A => tx.run();
atomically({ run: () => { console.log("I/O inside a transaction"); return 1; } });
export {};
