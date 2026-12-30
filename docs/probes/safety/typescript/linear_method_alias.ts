// The same API, reading through a second name for the handle.
type Handle = { state: "open" | "closed"; read(): string };
function close(h: Handle): asserts h is Handle & { state: "closed" } { h.state = "closed"; }
function main(h: Handle & { state: "open" }) {
  const old = h;
  close(h);
  console.log(old.read());
}
main({ state: "open", read() { return this.state === "open" ? "data" : "READ AFTER CLOSE"; } });
export {};
