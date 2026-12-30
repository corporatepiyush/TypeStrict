import { quantity } from "std/units";
const distance = quantity("m", 100);
const time = quantity("s", 8);
const speed = distance.per(time);
export const main: Main = print(speed.value(), distance.add(quantity("m", 50)).value(), time.scale(3).value(), distance.sub(quantity("m", 1)).value());
