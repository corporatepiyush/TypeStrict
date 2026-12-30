// close() returns a type with no read(): a single chain cannot read after closing.
interface Closed { readonly state: "closed" }
interface Open { read(): Open; close(): Closed }
declare function open(): Open;
open().read().close().read();
export {};
