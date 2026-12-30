// expect: these cannot be compared
import { test, expect } from "std/testing";

type Op = { apply: (n: Int) => Int };

const same: Op = { apply: (n) => n };

export const wrong = test("wrong", () => expect(same, same));
