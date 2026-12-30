// expect: `counterexample` makes up only what a schema can read: records, unions, lists, options, `Between` ranges, checked newtypes and plain values
export const main: Main = print(show(counterexample((f: (x: Int) => Int) => true).map((_) => 1)));
