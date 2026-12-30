// The minimum `noLib` needs, plus the two tricks our library can use.
interface Array<T> { readonly [n: number]: T }
interface Boolean {}
interface CallableFunction {}
interface Function {}
interface IArguments {}
interface NewableFunction {}
interface Number {}
interface Object {}
interface RegExp {}
interface String {}
type Uppercase<S extends string> = intrinsic;
interface SymbolConstructor { (): symbol }
declare const Symbol: SymbolConstructor;
