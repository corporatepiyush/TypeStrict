// expect: expected `Zone`, but this is `Option<Zone>`
import { instantAt, zoneNamed } from "std/time";
export const main: Main = print(instantAt(0).at(zoneNamed("UTC")).iso());
