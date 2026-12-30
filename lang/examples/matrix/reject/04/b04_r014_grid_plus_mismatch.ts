// expect: the grid shapes differ: 3×2 where 2×3 is needed
export const main: Main = print(gridOf(2, 3, (r, c) => 1.0).plus(gridOf(3, 2, (r, c) => 1.0)).sum());
