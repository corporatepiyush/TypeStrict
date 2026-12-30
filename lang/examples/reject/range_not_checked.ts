// expect: 400 is outside 0 to 100
const sized = (p: Between<0, 100>): string => p.show();
export const main: Main = print(sized(400));
