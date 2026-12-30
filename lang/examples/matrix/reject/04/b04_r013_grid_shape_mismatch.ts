// expect: the grid shapes differ: 2×3 where 3×3 is needed
export const main: Main = print(gridOf(2, 3, (r, c) => 1.0).mul(gridOf(2, 3, (r, c) => 1.0)).sum());
