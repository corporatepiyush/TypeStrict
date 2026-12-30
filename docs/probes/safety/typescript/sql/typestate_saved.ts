// Saving the value before close() brings the old type back.
type Closed = { state: "closed" };
type Open = { read(): string; close(): Closed };
function open(): Open {
  let live = true;
  return { read: () => (live ? "data" : "READ AFTER CLOSE"), close: () => ((live = false), { state: "closed" }) };
}
const file = open();
file.close();
console.log(file.read());
export {};
