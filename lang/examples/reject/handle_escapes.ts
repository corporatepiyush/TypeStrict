// expect: only plain data may leave a scope
export const leaked = reading("a", (file) => pure(file)).andThen((file) => file.read());
