// A library function can be handed to another as it is.
const wire = (n: Int): string => n.toU32().map(word32be).map((b) => b.hex()).orElse("does not fit");
export const main: Main = print(
  join(list("a", "b").map(utf8).map((b) => b.hex()), ","),
  join(list<Byte>(1, 2).map(byteOf).map((b) => b.hex()), ","),
  wire(258),
  wire(-1),
  int16be(-2).hex(),
  word16be(65535).hex(),
  int32be(-2).hex(),
);
