// JetStream 3.0 sync-file-system: in-memory hierarchical Directory/File tree,
// deterministic byte generation, 8-byte IEEE-754 byte-order swap + hash,
// post-order selective deletion, visitor traversals, and verification counts.

type File = { readonly data: Bytes };
type Dir = { readonly entries: Dict<string, Entry> };
type Entry =
  | { readonly tag: "file"; readonly file: File }
  | { readonly tag: "dir"; readonly dir: Dir };

type SwapState = { readonly dir: Dir; readonly lastHash: Int };
type PruneState = { readonly counter: Int; readonly bytesDeleted: Int; readonly removedFiles: Int };
type PruneResult = { readonly dir: Dir; readonly state: PruneState };
type CountVisit = { readonly files: Int; readonly dirs: Int };
type FileStats = { readonly files: Int; readonly bytes: Int };
type IterTotals = {
  readonly totalFiles: Int;
  readonly totalDirs: Int;
  readonly totalBytes: Int;
  readonly totalDeleted: Int;
  readonly lastHash: Int;
  readonly valid: boolean;
};

const maxDirCount: NonZero = 5000;
const maxFileCount = 1200;
const expectedFileCount = 1108;
const iterations = 12;

const emptyDir = (): Dir => ({ entries: dict<string, Entry>() });

const pad4 = (n: Int): string =>
  n < 10 ? `000${n.show()}`
  : n < 100 ? `00${n.show()}`
  : n < 1000 ? `0${n.show()}`
  : n.show();

const dirName = (id: Int): string => `dir-${pad4(id)}`;

// Exact pure-integer IEEE-754 little-endian float64 -> JS ToInt32 (data | 0).
const float64LeToInt32 = (
  b0: Int, b1: Int, b2: Int, b3: Int, b4: Int, b5: Int, b6: Int, b7: Int,
): Int32 => {
  const sign = b7.shiftRight(7).and(1);
  const exp = b7.and(0x7f).shiftLeft(4).or(b6.shiftRight(4));
  const e = exp - 1023;
  const frac = b6.and(0x0f).shiftLeft(48)
    .or(b5.shiftLeft(40))
    .or(b4.shiftLeft(32))
    .or(b3.shiftLeft(24))
    .or(b2.shiftLeft(16))
    .or(b1.shiftLeft(8))
    .or(b0);
  const mantissa = (1).shiftLeft(52).or(frac);
  const mag = e <= 52
    ? mantissa.shiftRight(52 - e).and(0xffffffff)
    : mantissa.and(0xffffffff).shiftLeft(e - 52).and(0xffffffff);
  const u32 = sign === 1 ? (0 - mag).and(0xffffffff) : mag;
  return exp === 0 || exp === 2047 || e < 0 || e >= 84
    ? (0).toI32Wrapping()
    : u32.toI32Wrapping();
};

const makeFile = (counter: Int): File => {
  const numBytes = (counter.toFloat() * 1192.18851371).trunc().toInt().orElse(0) % 2056;
  const nextCounter = counter + 1;
  const count = numBytes.natural().orElse(0);
  const data = packBytes(generate(count, (i) => ((i + nextCounter) % 256).toByteWrapping()));
  return { data: data };
};

const hashLoop = (data: Bytes, i: Int, limit: Int, hash: Int32): Int32 => {
  const w0 = data.int32At(i).orElse(0);
  const w1 = data.int32At(i + 4).orElse(0);
  const b0 = w0.shiftRight(24).and(0xff);
  const b1 = w0.shiftRight(16).and(0xff);
  const b2 = w0.shiftRight(8).and(0xff);
  const b3 = w0.and(0xff);
  const b4 = w1.shiftRight(24).and(0xff);
  const b5 = w1.shiftRight(16).and(0xff);
  const b6 = w1.shiftRight(8).and(0xff);
  const b7 = w1.and(0xff);
  const v = float64LeToInt32(b0, b1, b2, b3, b4, b5, b6, b7);
  return i < limit ? hashLoop(data, i + 8, limit, hash.xor(v)) : hash;
};

const swapByteOrder = (file: File): { readonly file: File; readonly hash: Int } => {
  const len = file.data.length();
  const limit = (len / 8) * 8;
  const initHash: Int32 = 0x1a2b3c4d;
  const hash = hashLoop(file.data, 0, limit, initHash).widen();
  const count = len.natural().orElse(0);
  const swapped = packBytes(generate(count, (j) =>
    file.data.at(j < limit ? j.xor(7) : j).orElse(0).toByteWrapping()));
  return { file: { data: swapped }, hash: hash };
};

const pathTo = (id: Int, acc: List<string>): List<string> =>
  id <= 0 ? acc : pathTo((id - 1) / 15, list(dirName(id)).concat(acc));

const addDirAt = (dir: Dir, path: List<string>, at: Int, name: string): Dir =>
  at >= path.len()
    ? match(dir.entries.get(name), {
        some: (_) => dir,
        none: () => ({ entries: dir.entries.set(name, { tag: "dir", dir: emptyDir() }) }),
      })
    : match(dir.entries.get(path.at(at)), {
        none: () => dir,
        some: (e) => match(e.value, {
          file: (_) => dir,
          dir: (sub) => ({
            entries: dir.entries.set(path.at(at), { tag: "dir", dir: addDirAt(sub.dir, path, at + 1, name) }),
          }),
        }),
      });

const addFileAt = (dir: Dir, path: List<string>, at: Int, name: string, file: File): Dir =>
  at >= path.len()
    ? match(dir.entries.get(name), {
        some: (_) => dir,
        none: () => ({ entries: dir.entries.set(name, { tag: "file", file: file }) }),
      })
    : match(dir.entries.get(path.at(at)), {
        none: () => dir,
        some: (e) => match(e.value, {
          file: (_) => dir,
          dir: (sub) => ({
            entries: dir.entries.set(path.at(at), { tag: "dir", dir: addFileAt(sub.dir, path, at + 1, name, file) }),
          }),
        }),
      });

const populateDirs = (root: Dir, nextId: Int): Dir => {
  const parentId = (nextId - 1) / 15;
  const parentPath = pathTo(parentId, list<string>());
  return nextId < maxDirCount
    ? populateDirs(addDirAt(root, parentPath, 0, dirName(nextId)), nextId + 1)
    : root;
};

const populateFiles = (root: Dir, fileCounter: Int): Dir => {
  const dirIdx = (fileCounter * 107) % maxDirCount;
  const targetPath = pathTo(dirIdx, list<string>());
  const f = makeFile(fileCounter + 1);
  return fileCounter < maxFileCount
    ? populateFiles(addFileAt(root, targetPath, 0, `file-${fileCounter.show()}`, f), fileCounter + 1)
    : root;
};

const setupDirectory = (): Dir => populateFiles(populateDirs(emptyDir(), 1), 0);

const fileCount = (dir: Dir): Int =>
  dir.entries.fold(0, (acc, _name, entry) => match(entry, {
    file: (_) => acc + 1,
    dir: (_) => acc,
  }));

const totalFileSize = (dir: Dir): Int =>
  dir.entries.fold(0, (acc, _name, entry) => match(entry, {
    file: (f) => acc + f.file.data.length(),
    dir: (d) => acc + totalFileSize(d.dir),
  }));

const swapAllFiles = (dir: Dir, lastHash: Int): SwapState => {
  const res = dir.entries.fold(
    { entries: dict<string, Entry>(), lastHash: lastHash },
    (acc, name, entry) => match(entry, {
      file: (f) => {
        const s = swapByteOrder(f.file);
        return { entries: acc.entries.set(name, { tag: "file", file: s.file }), lastHash: s.hash };
      },
      dir: (d) => {
        const sub = swapAllFiles(d.dir, acc.lastHash);
        return { entries: acc.entries.set(name, { tag: "dir", dir: sub.dir }), lastHash: sub.lastHash };
      },
    }),
  );
  return { dir: { entries: res.entries }, lastHash: res.lastHash };
};

const removeDirectFiles = (dir: Dir): { readonly dir: Dir; readonly removed: Int } => {
  const fileNames = dir.entries.fold(list<string>(), (acc, name, entry) => match(entry, {
    file: (_) => acc.append(name),
    dir: (_) => acc,
  }));
  const cleaned = fileNames.fold(dir.entries, (m, name) => m.remove(name));
  return { dir: { entries: cleaned }, removed: fileNames.len() };
};

// Post-order traversal matching forEachDirectoryRecursively(): visits subdirs before parent, excludes root.
const pruneSubdirs = (dir: Dir, state: PruneState): PruneResult => {
  const res = dir.entries.fold(
    { entries: dict<string, Entry>(), state: state },
    (acc, name, entry) => match(entry, {
      file: (_) => ({ entries: acc.entries.set(name, entry), state: acc.state }),
      dir: (d) => {
        const sub = pruneSubdirs(d.dir, acc.state);
        const child = sub.dir;
        const oldTotalSize = totalFileSize(child);
        const directFiles = fileCount(child);
        const nextCounter = directFiles === 0 ? sub.state.counter : sub.state.counter + 1;
        const shouldDelete = directFiles !== 0 && nextCounter % 13 === 0;
        const after = shouldDelete ? removeDirectFiles(child) : { dir: child, removed: 0 };
        const reduced = shouldDelete ? oldTotalSize - totalFileSize(after.dir) : 0;
        return {
          entries: acc.entries.set(name, { tag: "dir", dir: after.dir }),
          state: {
            counter: nextCounter,
            bytesDeleted: sub.state.bytesDeleted + reduced,
            removedFiles: sub.state.removedFiles + after.removed,
          },
        };
      },
    }),
  );
  return { dir: { entries: res.entries }, state: res.state };
};

const visitCount = (dir: Dir, acc: CountVisit): CountVisit =>
  dir.entries.fold({ files: acc.files, dirs: acc.dirs + 1 }, (st, _name, entry) => match(entry, {
    file: (_) => ({ files: st.files + 1, dirs: st.dirs }),
    dir: (d) => visitCount(d.dir, st),
  }));

const visitDracula = (dir: Dir, bytes: Int): Int =>
  dir.entries.fold(bytes, (b, _name, entry) => match(entry, {
    file: (f) => b + f.file.data.length(),
    dir: (d) => visitDracula(d.dir, b),
  }));

const collectFileStats = (dir: Dir, acc: FileStats): FileStats =>
  dir.entries.fold(acc, (st, _name, entry) => match(entry, {
    file: (f) => ({ files: st.files + 1, bytes: st.bytes + f.file.data.length() }),
    dir: (d) => collectFileStats(d.dir, st),
  }));

const countSubdirs = (dir: Dir, acc: Int): Int =>
  dir.entries.fold(acc, (c, _name, entry) => match(entry, {
    file: (_) => c,
    dir: (d) => countSubdirs(d.dir, c) + 1,
  }));

const runOne = (): {
  readonly files: Int;
  readonly dirs: Int;
  readonly bytes: Int;
  readonly deleted: Int;
  readonly hash: Int;
  readonly ok: boolean;
} => {
  const fs0 = setupDirectory();
  const swapped = swapAllFiles(fs0, 0);
  const pruned = pruneSubdirs(swapped.dir, { counter: 0, bytesDeleted: 0, removedFiles: 0 });
  const cv = visitCount(pruned.dir, { files: 0, dirs: 0 });
  const draculaBytes = visitDracula(pruned.dir, 0);
  const stats = collectFileStats(pruned.dir, { files: 0, bytes: 0 });
  const dirCount = 1 + countSubdirs(pruned.dir, 0);
  const valid = pruned.state.bytesDeleted > 0
    && cv.files === stats.files
    && draculaBytes === stats.bytes
    && cv.dirs === dirCount
    && stats.files === expectedFileCount;
  return {
    files: stats.files,
    dirs: dirCount,
    bytes: stats.bytes,
    deleted: pruned.state.bytesDeleted,
    hash: swapped.lastHash,
    ok: valid,
  };
};

const runLoop = (left: Int, acc: IterTotals): IterTotals => {
  const r = runOne();
  const next: IterTotals = {
    totalFiles: acc.totalFiles + r.files,
    totalDirs: acc.totalDirs + r.dirs,
    totalBytes: acc.totalBytes + r.bytes,
    totalDeleted: acc.totalDeleted + r.deleted,
    lastHash: r.hash,
    valid: acc.valid && r.ok,
  };
  return left <= 1 ? next : runLoop(left - 1, next);
};

const res = runLoop(iterations, {
  totalFiles: 0,
  totalDirs: 0,
  totalBytes: 0,
  totalDeleted: 0,
  lastHash: 0,
  valid: true,
});

export const main: Main = print(
  `files=${res.totalFiles.show()} dirs=${res.totalDirs.show()} bytes=${res.totalBytes.show()} deleted=${res.totalDeleted.show()} hash=${res.lastHash.show()} valid=${text(res.valid)}`,
);
