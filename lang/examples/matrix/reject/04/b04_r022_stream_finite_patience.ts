// expect: wrong number of arguments: this takes 1, and 2 were given
export const main: Main = print(show(stream(list(1)).filter((x) => x > 1, 3).toList()));
