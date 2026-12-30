// Operators work on ranged, non-zero and natural integers as they do on any integer.
type T = { w: Between<-10, 10>; n: NonZero; u: Natural };
const f = (t: T): string => `${t.w + 0} ${t.w * t.w} ${t.w > 0} ${100 / t.n} ${t.u - 1} ${t.w === 3} ${-t.w} ${t.n + t.u}`;
export const main: Main = print(f({ w: between<-10, 10>(5).orElse(0), n: 7, u: 9 }));
