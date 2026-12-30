const func = (go: Int, type_: Int, range_: Int, len: Int): Int => go + type_ + range_ + len;
const map = (chan: Int): Int => chan;
const defer = 1;
const string_ = "s";
const init = (rt: Int): Int => map(rt);
export const main: Main = print(func(defer, init(2), 3, 4).show(), string_);
