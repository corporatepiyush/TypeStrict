// HTTP/1.1 adapter for apps/notes, sharing the hardened parser and reply writer in lang/lib/http (`L16`).
import {
  type Request as LibRequest,
  type BadRequest as LibBadRequest,
  readRequest as libReadRequest,
  writeReply as libWriteReply,
  reply as libReply,
} from "../../lang/lib/http";

export type Request = LibRequest;
export type Reply = { status: Int; reason: string; contentType: string; body: string };
export type BadRequest = LibBadRequest;

export const readRequest = (socket: Socket): IO<Request, SocketError | BadRequest, "net"> =>
  libReadRequest(socket);

export const writeReply = (socket: Socket, r: Reply, keepAlive: boolean): IO<Unit, SocketError, "net"> =>
  libWriteReply(socket, libReply(r.status, r.reason, r.contentType, r.body), keepAlive, false);
