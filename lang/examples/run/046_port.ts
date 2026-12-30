const describe = (n: Int): string => port.parse(n).map((p) => "port " + p.unwrap().show()).orElse("invalid " + n.show());
export const main: Main = print(describe(8080), describe(0), describe(70000));
