import { database } from "./engine.ts";
export const query = database({
  users: [
    { id: 1, name: "ada", age: 36, admin: true },
    { id: 2, name: "bob", age: 17, admin: false },
  ],
  posts: [{ id: 1, author: 1, title: "types" }],
});
