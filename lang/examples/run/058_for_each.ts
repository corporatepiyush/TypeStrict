export const main: Main = forEach(range(1, 6), (n) => print("item", n.show()).map(() => n * n))
  .andThen((squares) => print("squares", join(squares.map((s) => s.show()), ",")));
