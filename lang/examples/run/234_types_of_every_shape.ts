// Types Go has no shape for: more than 64 fields, unions of numbers or of unlike things, a union
// told apart by another field than `tag`, part of a union, an alias holding itself, `$` in names.
type Wide = { f0: Int; f1: Int; f2: Int; f3: Int; f4: Int; f5: Int; f6: Int; f7: Int; f8: Int; f9: Int; f10: Int; f11: Int; f12: Int; f13: Int; f14: Int; f15: Int; f16: Int; f17: Int; f18: Int; f19: Int; f20: Int; f21: Int; f22: Int; f23: Int; f24: Int; f25: Int; f26: Int; f27: Int; f28: Int; f29: Int; f30: Int; f31: Int; f32: Int; f33: Int; f34: Int; f35: Int; f36: Int; f37: Int; f38: Int; f39: Int; f40: Int; f41: Int; f42: Int; f43: Int; f44: Int; f45: Int; f46: Int; f47: Int; f48: Int; f49: Int; f50: Int; f51: Int; f52: Int; f53: Int; f54: Int; f55: Int; f56: Int; f57: Int; f58: Int; f59: Int; f60: Int; f61: Int; f62: Int; f63: Int; f64: Int; f65: Int; f66: Int; f67: Int; f68: Int; f69: Int };
type D = 1 | 2 | 3;
type J = Int | List<J>;
type Shape = { kind: "dot" } | { kind: "box"; side: Int };
type S = { tag: "a" } | { tag: "b" } | { tag: "c" };
type AB = Extract<S, { tag: "a" | "b" }>;
const wide = schema<Wide>();
const shapes = schema<Shape>();
const d: D = 2;
const either = (x: Int | string): Int | string => x;
const count = (j: J): Int => 1;
const side = (s: Shape): Int => s.kind === "box" ? s.side : 0;
const part = (s: AB): Int => match(s, { a: () => 1, b: () => 2 });
const a$b: Int = 4;
export const main: Main = print(
  match(wide.decode(untrustedOf(utf8(wide.encode({ f0: 0, f1: 1, f2: 2, f3: 3, f4: 4, f5: 5, f6: 6, f7: 7, f8: 8, f9: 9, f10: 10, f11: 11, f12: 12, f13: 13, f14: 14, f15: 15, f16: 16, f17: 17, f18: 18, f19: 19, f20: 20, f21: 21, f22: 22, f23: 23, f24: 24, f25: 25, f26: 26, f27: 27, f28: 28, f29: 29, f30: 30, f31: 31, f32: 32, f33: 33, f34: 34, f35: 35, f36: 36, f37: 37, f38: 38, f39: 39, f40: 40, f41: 41, f42: 42, f43: 43, f44: 44, f45: 45, f46: 46, f47: 47, f48: 48, f49: 49, f50: 50, f51: 51, f52: 52, f53: 53, f54: 54, f55: 55, f56: 56, f57: 57, f58: 58, f59: 59, f60: 60, f61: 61, f62: 62, f63: 63, f64: 64, f65: 65, f66: 66, f67: 67, f68: 68, f69: 69 })))), { ok: (v) => v.value.f0 + v.value.f69, err: (_) => -1 }),
  d, either(1) === either(1), either("a") === either("a"), count(list<J>(1, list<J>(2))),
  side({ kind: "box", side: 3 }) + side({ kind: "dot" }), show({ kind: "box", side: 3 }),
  shapes.encode({ kind: "box", side: 3 }),
  match(shapes.decode(untrustedOf(utf8(shapes.encode({ kind: "dot" })))), { ok: (v) => v.value.kind, err: (_) => "?" }),
  part({ tag: "b" }), a$b,
);
