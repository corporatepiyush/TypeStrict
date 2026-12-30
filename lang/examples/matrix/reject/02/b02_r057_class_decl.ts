// expect: classes do not exist
class C { a = 1; }
export const main: Main = print(new C().a);
