// expect: only plain data may leave a scope
export const leaked = scoped((scope) => scope.fork(pure(1))).andThen((fiber) => fiber.join());
