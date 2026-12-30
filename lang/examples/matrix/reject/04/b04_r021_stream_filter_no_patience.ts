// expect: a filter on an endless stream says how many items in a row it may reject: `filter(keep, 1000)`
export const main: Main = print(show(countFrom(0).filter((x) => x > 1).take(2).toList()));
