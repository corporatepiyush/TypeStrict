// expect: the vectors differ in length: 1 where 2 is needed
export const main: Main = print(vec(1, 2).zip(vec(1)).toList().len());
