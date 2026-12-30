// Control for linear_method: reading before close is accepted.
type Handle = { state: "open" | "closed"; read(): string };
function close(h: Handle): asserts h is Handle & { state: "closed" } { h.state = "closed"; }
function main(h: Handle & { state: "open" }) {
  console.log(h.read());
  close(h);
}
main({ state: "open", read() { return "data"; } });
export {};
