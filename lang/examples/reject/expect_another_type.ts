// expect: expected `Int`, but this is `string`
import { test, expect } from "std/testing";

export const wrong = test("wrong", () => expect(1 + 1, "2"));
