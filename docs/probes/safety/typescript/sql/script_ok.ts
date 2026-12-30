import { script } from "./script.ts";
const start = ["open a", "read a"] as const;
script([...start, "alias b a", "read b", "close a"]);
