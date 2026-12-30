const frame = (data: Bytes): Option<Bytes> => data.length().toU16().map((n) => word16be(n).concat(data));
const length = (head: Bytes): Natural => head.int16At(0).andThen((n) => n.natural()).orElse(0);
const receive = (s: Socket): IO<Bytes, SocketError, "net"> => s.readExactly(2).andThen((head) => s.readExactly(length(head)));
const send = (s: Socket, data: Bytes): IO<Unit, SocketError, "net"> => match(frame(data), { some: (f) => s.write(f.value), none: () => pure(unit) });
const upper = (s: Socket): IO<Unit, SocketError, "net"> => receive(s).andThen((d) => send(s, utf8(d.text().orElse("").toUpperCase())).andThen((_) => upper(s)));
const call = (s: Socket, text: string): IO<string, SocketError, "net"> => send(s, utf8(text)).andThen((_) => receive(s)).map((b) => b.text().orElse("?"));
const all = withListener(upper, (p) => parallel(range(0, 3), (_) => connecting("127.0.0.1", p, (s) => forEach(list<string>("abcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabcabc", "", "", "é", ""), (m) => call(s, m)))));
export const main: Main = all.map((r) => r.map((x) => join(x, "|"))).andThen((r) => print(join(r, "\n"))).recover((e) => print(e.tag));
