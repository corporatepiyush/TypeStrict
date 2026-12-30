import { Secret, secret } from "std/secrets";
type Login = { user: string; password: Secret<string> };
const codec = schema<Login>();
const login: Login = { user: "u", password: secret("hunter2") };
export const main: Main = print(codec.encode(login), login.password.matches("hunter2"), login.password.matches("x"), login.password.map((p) => p.length()).reveal("length audit").show());
