// JetStream 3.0 async-file-system: hierarchical filesystem using TypeStrict IO,
// Do-notation, and STM Ref cells (atomically) for mutable directories, files, and visitors.

type FsError =
  | { readonly tag: "duplicate"; readonly name: string }
  | { readonly tag: "missing"; readonly name: string };

type File = { readonly data: Ref<Bytes> };
type Dir = { readonly entries: Ref<Dict<string, Entry>> };
type Entry =
  | { readonly tag: "file"; readonly file: File }
  | { readonly tag: "dir"; readonly dir: Dir };

type IterResult = {
  readonly files: Int;
  readonly dirs: Int;
  readonly bytes: Int;
  readonly deleted: Int;
  readonly hash: Int;
  readonly ok: boolean;
};

type Totals = {
  readonly totalFiles: Int;
  readonly totalDirs: Int;
  readonly totalBytes: Int;
  readonly totalDeleted: Int;
  readonly lastHash: Int;
  readonly valid: boolean;
};

const maxDirCount = 2500;
const maxFileCount = 800;
const expectedFileCount = 739;
const iterations = 10;

const pad2 = (n: Int): string => n < 10 ? `0${n.show()}` : n.show();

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

const makeFileBytes = (counter: Int): Bytes => {
  const numBytes = (counter.toFloat() * 1192.18851371).trunc().toInt().orElse(0) % 2056;
  const nextCounter = counter + 1;
  const count = numBytes.natural().orElse(0);
  return packBytes(generate(count, (i) => ((i + nextCounter) % 256).toByteWrapping()));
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

const swapBytes = (data: Bytes): { readonly bytes: Bytes; readonly hash: Int } => {
  const len = data.length();
  const limit = (len / 8) * 8;
  const initHash: Int32 = 0x1a2b3c4d;
  const hash = hashLoop(data, 0, limit, initHash).widen();
  const count = len.natural().orElse(0);
  const swapped = packBytes(generate(count, (j) =>
    data.at(j < limit ? j.xor(7) : j).orElse(0).toByteWrapping()));
  return { bytes: swapped, hash: hash };
};

const makeDir = (): IO<Dir, never, "task"> =>
  atomically(ref(dict<string, Entry>())).map((entries) => ({ entries: entries }));

const addDirectory = (parent: Dir, name: string): IO<Dir, FsError, "task"> => Do(function* () {
  const existing = yield* atomically(parent.entries.read());
  const dup = match(existing.get(name), { some: (_) => true, none: () => false });
  const child = yield* dup ? fail({ tag: "duplicate", name: name }) : makeDir();
  yield* atomically(parent.entries.update((m) => m.set(name, { tag: "dir", dir: child })));
  return child;
});

const addFile = (parent: Dir, name: string, data: Bytes): IO<File, FsError, "task"> => Do(function* () {
  const existing = yield* atomically(parent.entries.read());
  const dup = match(existing.get(name), { some: (_) => true, none: () => false });
  const cell = yield* dup ? fail({ tag: "duplicate", name: name }) : atomically(ref(data));
  const file: File = { data: cell };
  yield* atomically(parent.entries.update((m) => m.set(name, { tag: "file", file: file })));
  return file;
});

const rmFile = (dir: Dir, name: string): IO<Unit, FsError, "task"> => Do(function* () {
  const existed = yield* atomically(Do(function* () {
    const m = yield* dir.entries.read();
    const present = match(m.get(name), { some: (_) => true, none: () => false });
    yield* present ? dir.entries.write(m.remove(name)) : done(unit);
    return present;
  }));
  return yield* existed ? pure(unit) : fail({ tag: "missing", name: name });
});

const addChildren = (parent: Dir, i: Int, dirs: List<Dir>): IO<List<Dir>, FsError, "task"> =>
  i >= 15 || dirs.len() > maxDirCount
    ? pure(dirs)
    : Do(function* () {
        const child = yield* addDirectory(parent, `dir-${pad2(i)}`);
        return yield* addChildren(parent, i + 1, dirs.append(child));
      });

const populateDirs = (dirs: List<Dir>, idx: Int): IO<List<Dir>, FsError, "task"> =>
  idx >= dirs.len() || dirs.len() > maxDirCount
    ? pure(dirs)
    : Do(function* () {
        const nextDirs = yield* addChildren(dirs.at(idx), 0, dirs);
        return yield* populateDirs(nextDirs, idx + 1);
      });

const populateFiles = (dirs: List<Dir>, dirCount: NonZero, fileCounter: Int): IO<Unit, FsError, "task"> =>
  fileCounter >= maxFileCount
    ? pure(unit)
    : Do(function* () {
        const dirIdx = (fileCounter * 107) % dirCount;
        const target = dirs.at(dirIdx);
        const bytes = makeFileBytes(fileCounter + 1);
        yield* addFile(target, `file-${fileCounter.show()}`, bytes).map((_) => unit);
        return yield* populateFiles(dirs, dirCount, fileCounter + 1);
      });

const setupDirectory = (): IO<Dir, FsError, "task"> => Do(function* () {
  const root = yield* makeDir();
  const dirs = yield* populateDirs(list(root), 0);
  const count = dirs.len().nonZero().orElse(1);
  yield* populateFiles(dirs, count, 0);
  return root;
});

const listEntries = (dir: Dir): IO<List<{ readonly name: string; readonly entry: Entry }>, never, "task"> =>
  atomically(dir.entries.read()).map((m) =>
    m.fold(list<{ readonly name: string; readonly entry: Entry }>(), (acc, name, entry) =>
      acc.append({ name: name, entry: entry })));

const fileCount = (dir: Dir): IO<Int, never, "task"> =>
  atomically(dir.entries.read()).map((m) =>
    m.fold(0, (acc, _name, entry) => match(entry, {
      file: (_) => acc + 1,
      dir: (_) => acc,
    })));

const totalFileSize = (dir: Dir): IO<Int, never, "task"> => Do(function* () {
  const items = yield* listEntries(dir);
  const sizes = yield* forEach(items, (it) => match(it.entry, {
    file: (f) => atomically(f.file.data.read()).map((b) => b.length()),
    dir: (d) => totalFileSize(d.dir),
  }));
  return sizes.sum();
});

const swapFile = (file: File): IO<Int, never, "task"> => Do(function* () {
  const data = yield* atomically(file.data.read());
  const swapped = swapBytes(data);
  yield* atomically(file.data.write(swapped.bytes));
  return swapped.hash;
});

const swapAllFiles = (dir: Dir, lastHashRef: Ref<Int>): IO<Unit, never, "task"> => Do(function* () {
  const items = yield* listEntries(dir);
  yield* forEach(items, (it) => match(it.entry, {
    file: (f) => Do(function* () {
      const h = yield* swapFile(f.file);
      yield* atomically(lastHashRef.write(h));
      return unit;
    }),
    dir: (d) => swapAllFiles(d.dir, lastHashRef),
  })).map((_) => unit);
  return unit;
});

const deleteDirectFiles = (dir: Dir): IO<Unit, FsError, "task"> => Do(function* () {
  const items = yield* listEntries(dir);
  const fileNames = items.fold(list<string>(), (acc, it) => match(it.entry, {
    file: (_) => acc.append(it.name),
    dir: (_) => acc,
  }));
  yield* forEach(fileNames, (name) => rmFile(dir, name)).map((_) => unit);
  return unit;
});

// Post-order traversal matching async forEachDirectoryRecursively(): visits subdirs before parent, excludes root.
const pruneSubdirs = (
  dir: Dir, counterRef: Ref<Int>, bytesDeletedRef: Ref<Int>,
): IO<Unit, FsError, "task"> => Do(function* () {
  const items = yield* listEntries(dir);
  yield* forEach(items, (it) => match(it.entry, {
    file: (_) => pure(unit),
    dir: (d) => Do(function* () {
      yield* pruneSubdirs(d.dir, counterRef, bytesDeletedRef);
      const oldTotalSize = yield* totalFileSize(d.dir);
      const fc = yield* fileCount(d.dir);
      const shouldDelete = yield* fc === 0
        ? pure(false)
        : atomically(Do(function* () {
            const c = yield* counterRef.read();
            const next = c + 1;
            yield* counterRef.write(next);
            return next % 13 === 0;
          }));
      yield* shouldDelete
        ? Do(function* () {
            yield* deleteDirectFiles(d.dir);
            const newTotalSize = yield* totalFileSize(d.dir);
            yield* atomically(bytesDeletedRef.update((b) => b + (oldTotalSize - newTotalSize)));
            return unit;
          })
        : pure(unit);
      return unit;
    }),
  })).map((_) => unit);
  return unit;
});

const visitCount = (dir: Dir, fileCountRef: Ref<Int>, dirCountRef: Ref<Int>): IO<Unit, never, "task"> => Do(function* () {
  yield* atomically(dirCountRef.update((n) => n + 1));
  const items = yield* listEntries(dir);
  yield* forEach(items, (it) => match(it.entry, {
    file: (_) => atomically(fileCountRef.update((n) => n + 1)),
    dir: (d) => visitCount(d.dir, fileCountRef, dirCountRef),
  })).map((_) => unit);
  return unit;
});

const visitDracula = (dir: Dir, bytesRef: Ref<Int>): IO<Unit, never, "task"> => Do(function* () {
  const items = yield* listEntries(dir);
  yield* forEach(items, (it) => match(it.entry, {
    file: (f) => Do(function* () {
      const b = yield* atomically(f.file.data.read());
      yield* atomically(bytesRef.update((n) => n + b.length()));
      return unit;
    }),
    dir: (d) => visitDracula(d.dir, bytesRef),
  })).map((_) => unit);
  return unit;
});

const collectFileStats = (dir: Dir, filesRef: Ref<Int>, bytesRef: Ref<Int>): IO<Unit, never, "task"> => Do(function* () {
  const items = yield* listEntries(dir);
  yield* forEach(items, (it) => match(it.entry, {
    file: (f) => Do(function* () {
      const b = yield* atomically(f.file.data.read());
      yield* atomically(Do(function* () {
        yield* filesRef.update((n) => n + 1);
        yield* bytesRef.update((n) => n + b.length());
        return unit;
      }));
      return unit;
    }),
    dir: (d) => collectFileStats(d.dir, filesRef, bytesRef),
  })).map((_) => unit);
  return unit;
});

const countSubdirs = (dir: Dir, dirsRef: Ref<Int>): IO<Unit, never, "task"> => Do(function* () {
  const items = yield* listEntries(dir);
  yield* forEach(items, (it) => match(it.entry, {
    file: (_) => pure(unit),
    dir: (d) => Do(function* () {
      yield* countSubdirs(d.dir, dirsRef);
      yield* atomically(dirsRef.update((n) => n + 1));
      return unit;
    }),
  })).map((_) => unit);
  return unit;
});

const runOne = (): IO<IterResult, FsError, "task"> => Do(function* () {
  const fs = yield* setupDirectory();
  const lastHashRef = yield* atomically(ref(0));
  yield* swapAllFiles(fs, lastHashRef);

  const counterRef = yield* atomically(ref(0));
  const bytesDeletedRef = yield* atomically(ref(0));
  yield* pruneSubdirs(fs, counterRef, bytesDeletedRef);

  const cvFiles = yield* atomically(ref(0));
  const cvDirs = yield* atomically(ref(0));
  yield* visitCount(fs, cvFiles, cvDirs);

  const draculaBytes = yield* atomically(ref(0));
  yield* visitDracula(fs, draculaBytes);

  const statFiles = yield* atomically(ref(0));
  const statBytes = yield* atomically(ref(0));
  yield* collectFileStats(fs, statFiles, statBytes);

  const statDirs = yield* atomically(ref(1));
  yield* countSubdirs(fs, statDirs);

  const summary = yield* atomically(Do(function* () {
    const f = yield* statFiles.read();
    const d = yield* statDirs.read();
    const b = yield* statBytes.read();
    const del = yield* bytesDeletedRef.read();
    const h = yield* lastHashRef.read();
    const cf = yield* cvFiles.read();
    const cd = yield* cvDirs.read();
    const db = yield* draculaBytes.read();
    const valid = del > 0 && cf === f && db === b && cd === d && f === expectedFileCount;
    return { files: f, dirs: d, bytes: b, deleted: del, hash: h, ok: valid };
  }));
  return summary;
});

const runIterations = (left: Int, acc: Totals): IO<Totals, FsError, "task"> =>
  left <= 0
    ? pure(acc)
    : Do(function* () {
        const r = yield* runOne();
        const next: Totals = {
          totalFiles: acc.totalFiles + r.files,
          totalDirs: acc.totalDirs + r.dirs,
          totalBytes: acc.totalBytes + r.bytes,
          totalDeleted: acc.totalDeleted + r.deleted,
          lastHash: r.hash,
          valid: acc.valid && r.ok,
        };
        return yield* runIterations(left - 1, next);
      });

export const main: Main = Do(function* () {
  const res = yield* runIterations(iterations, {
    totalFiles: 0,
    totalDirs: 0,
    totalBytes: 0,
    totalDeleted: 0,
    lastHash: 0,
    valid: true,
  });
  yield* print(
    `files=${res.totalFiles.show()} dirs=${res.totalDirs.show()} bytes=${res.totalBytes.show()} deleted=${res.totalDeleted.show()} hash=${res.lastHash.show()} valid=${text(res.valid)}`,
  );
  return unit;
}).recover((e) => print(match(e, {
  duplicate: (x) => `error: duplicate ${x.name}`,
  missing: (x) => `error: missing ${x.name}`,
})));
