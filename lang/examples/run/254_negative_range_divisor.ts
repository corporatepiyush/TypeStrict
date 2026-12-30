const b: Between<-2, -1> = between<-2, -1>(-2).orElse(-1);
export const main: Main = print(7 / b);
