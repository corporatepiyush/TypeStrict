// Binary access and the tree of files. Paths stay inside the directory the program runs in.
interface Reader { readBytes(): IO<Bytes, FileError, "fs"> }
interface Writer {
  writeBytes(data: Bytes): IO<Unit, FileError, "fs">;
  appendBytes(data: Bytes): IO<Unit, FileError, "fs">;
}
declare function makeDirectory(path: string): IO<Unit, FileError, "fs">; // and its parents
declare function renameFile(from: string, to: string): IO<Unit, FileError, "fs">; // replaces `to` at once
declare function fileSize(path: string): IO<Int, FileError, "fs">;
declare function modifiedAt(path: string): IO<import("std/time").Instant, FileError, "fs">;
