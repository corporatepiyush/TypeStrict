import { Instant, instantAt, utc } from "std/time";
export const year = (millis: Int): Int => instantAt(millis).at(utc).year();
export const at = (millis: Int): Instant => instantAt(millis);
