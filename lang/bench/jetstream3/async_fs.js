// JetStream 3.0 async-file-system twin in standalone JavaScript.
"use strict";

function computeIsLittleEndian() {
  const buf = new ArrayBuffer(4);
  const dv = new DataView(buf);
  dv.setUint32(0, 0x11223344, true);
  return new Uint8Array(buf)[0] === 0x44;
}

const isLittleEndian = computeIsLittleEndian();

async function* randomFileContents() {
  let counter = 1;
  while (true) {
    const numBytes = (((counter * 1192.18851371) | 0) % 2056);
    counter++;
    const result = new ArrayBuffer(numBytes);
    const view = new Uint8Array(result);
    for (let i = 0; i < numBytes; ++i)
      view[i] = (i + counter) % 256;
    yield new DataView(result);
  }
}

class File {
  constructor(dataView) {
    this._data = dataView;
  }
  get data() { return this._data; }
  get byteLength() { return this._data.byteLength; }
  swapByteOrder() {
    let hash = 0x1a2b3c4d;
    const limit = Math.floor(this._data.byteLength / 8) * 8;
    for (let i = 0; i < limit; i += 8) {
      const data = this._data.getFloat64(i, isLittleEndian);
      this._data.setFloat64(i, data, !isLittleEndian);
      hash ^= data | 0;
    }
    return hash;
  }
}

class Directory {
  constructor() {
    this.structure = new Map();
  }
  async addFile(name, file) {
    const entry = this.structure.get(name);
    if (entry !== undefined) throw new Error("Duplicate entry: " + name);
    this.structure.set(name, file);
    return file;
  }
  async addDirectory(name, directory = new Directory()) {
    const entry = this.structure.get(name);
    if (entry !== undefined) throw new Error("Duplicate entry: " + name);
    this.structure.set(name, directory);
    return directory;
  }
  async* ls() {
    for (const [name, entry] of this.structure)
      yield { name, entry, isDirectory: entry instanceof Directory };
  }
  async* forEachFile() {
    for await (const item of this.ls()) {
      if (!item.isDirectory) yield item;
    }
  }
  async* forEachFileRecursively() {
    for await (const item of this.ls()) {
      if (item.isDirectory) {
        for await (const file of item.entry.forEachFileRecursively())
          yield file;
      } else {
        yield item;
      }
    }
  }
  async* forEachDirectoryRecursively() {
    for await (const item of this.ls()) {
      if (!item.isDirectory) continue;
      for await (const dirItem of item.entry.forEachDirectoryRecursively())
        yield dirItem;
      yield item;
    }
  }
  async fileCount() {
    let count = 0;
    for await (const item of this.ls()) {
      if (!item.isDirectory) ++count;
    }
    return count;
  }
  async totalFileSize() {
    let size = 0;
    for await (const { entry: file } of this.forEachFileRecursively())
      size += file.byteLength;
    return size;
  }
  async rm(name) {
    return this.structure.delete(name);
  }
  async visit(visitor) {
    visitor.visitDir(undefined, this);
    for await (const { name, entry, isDirectory } of this.ls()) {
      if (isDirectory) await entry.visit(visitor);
      else visitor.visitFile(name, entry);
    }
  }
}

const MAX_DIR_COUNT = 2500;
const MAX_FILE_COUNT = 800;
const EXPECTED_FILE_COUNT = 739;
const ITERATIONS = 10;

function pad2(n) {
  return String(n).padStart(2, "0");
}

async function setupDirectory() {
  const fs = new Directory();
  const dirs = [fs];
  for (const dir of dirs) {
    for (let i = 0; i < 15; ++i) {
      if (dirs.length <= MAX_DIR_COUNT) {
        dirs.push(await dir.addDirectory(`dir-${pad2(i)}`));
      }
    }
  }
  let fileCounter = 0;
  for await (const fileContents of randomFileContents()) {
    const dirIndex = fileCounter * 107;
    const dir = dirs[dirIndex % dirs.length];
    await dir.addFile(`file-${fileCounter}`, new File(fileContents));
    fileCounter++;
    if (fileCounter >= MAX_FILE_COUNT) break;
  }
  return fs;
}

class CountVisitor {
  constructor() { this.fileCount = 0; this.dirCount = 0; }
  visitFile() { this.fileCount++; }
  visitDir() { this.dirCount++; }
}

class CountDracula {
  constructor() { this.bytes = 0; }
  visitFile(_name, file) { this.bytes += file.byteLength; }
  visitDir() {}
}

(async () => {
  let totalFiles = 0;
  let totalDirs = 0;
  let totalBytes = 0;
  let totalDeleted = 0;
  let lastHash = 0;
  let valid = true;

  for (let iter = 0; iter < ITERATIONS; iter++) {
    const fs = await setupDirectory();

    for await (const { entry: file } of fs.forEachFileRecursively()) {
      lastHash = file.swapByteOrder();
    }

    let bytesDeleted = 0;
    let counter = 0;
    for await (const { entry: dir } of fs.forEachDirectoryRecursively()) {
      const oldTotalSize = await dir.totalFileSize();
      if ((await dir.fileCount()) === 0) continue;
      counter++;
      if (counter % 13 !== 0) continue;
      for await (const { name } of dir.forEachFile()) {
        if (!(await dir.rm(name))) throw new Error("rm failed");
      }
      bytesDeleted += oldTotalSize - (await dir.totalFileSize());
    }

    const cv = new CountVisitor();
    await fs.visit(cv);
    const cd = new CountDracula();
    await fs.visit(cd);

    let fileCount = 0;
    let fileBytes = 0;
    for await (const { entry: file } of fs.forEachFileRecursively()) {
      fileCount++;
      fileBytes += file.byteLength;
    }
    let dirCount = 1;
    for await (const _ of fs.forEachDirectoryRecursively()) {
      dirCount++;
    }

    const iterOk = bytesDeleted > 0
      && cv.fileCount === fileCount
      && cd.bytes === fileBytes
      && cv.dirCount === dirCount
      && fileCount === EXPECTED_FILE_COUNT;
    valid = valid && iterOk;
    totalFiles += fileCount;
    totalDirs += dirCount;
    totalBytes += fileBytes;
    totalDeleted += bytesDeleted;
  }

  console.log(`files=${totalFiles} dirs=${totalDirs} bytes=${totalBytes} deleted=${totalDeleted} hash=${lastHash} valid=${valid}`);
})();
