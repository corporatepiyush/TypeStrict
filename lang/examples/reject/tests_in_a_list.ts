// expect: holds tests and they would not be run
import { test, truth } from "std/testing";

export const many = list(test("in a list", () => truth(false)));
