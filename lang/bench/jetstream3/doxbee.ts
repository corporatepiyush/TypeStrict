// JetStream 3.0 doxbee-async / doxbee-promise: transactional document-versioning workflow
// ported with TypeStrict Do(function* () { ... }), IO, Result, and forEach/parallel batches
// (blob put, uuid/path lookup, version hash & insert, conditional file query/insert,
// FileVersion insert, File update, commit, and rollback error path).

type Account = { readonly id: Int; readonly bucket: Int };
type BlobStore = { readonly bucket: Int };
type Tx = { readonly txId: Int; readonly token: Int };

type FileRow = {
  readonly id: Int;
  readonly userAccountId: Int;
  readonly name: string;
  readonly version: Int;
};

type VersionRow = {
  readonly id: Int;
  readonly userAccountId: Int;
  readonly blobId: Int;
  readonly creatorId: Int;
  readonly previousId: Option<Int>;
};

type FileVersionRow = {
  readonly fileId: Int;
  readonly versionId: Int;
};

type QueryPlan = {
  readonly kind: Int;
  readonly targetId: Int;
  readonly payloadHash: Int;
};

type DbError =
  | { readonly tag: "invalidVersion"; readonly code: Int }
  | { readonly tag: "conflict"; readonly fileId: Int };

type TxOutcome = {
  readonly fileId: Int;
  readonly versionId: Int;
  readonly commitCode: Int;
  readonly createdNew: boolean;
};

type BatchStats = {
  readonly committed: Int;
  readonly rolledBack: Int;
  readonly created: Int;
  readonly updated: Int;
  readonly checksum: Int;
};

const userAccountId = 1;
const defaultAccount: Account = { id: 1, bucket: 17 };
const modBase: NonZero = 1000000007;
const txPerIter = 10000;
const iterations = 45;

const blobManagerCreate = (acct: Account): BlobStore => ({ bucket: acct.bucket });

const blobPut = (blob: BlobStore, streamId: Int): IO<Int, DbError, never> =>
  pure((streamId * 31 + blob.bucket * 13 + 7) % modBase);

const dbBegin = (streamId: Int): Tx => ({
  txId: streamId + 1,
  token: (streamId * 17 + 23) % modBase,
});

const byUuidOrPathGet = (idOrPath: string, streamId: Int): IO<Option<FileRow>, DbError, never> =>
  streamId % 11 === 0
    ? pure(some({
        id: streamId + 50000,
        userAccountId: userAccountId,
        name: idOrPath,
        version: (streamId * 7 + 3) % modBase,
      }))
    : pure(none());

// Pure Result step composed directly inside IO Do-blocks via `yield*`.
const createVersionHash = (
  acctId: Int, blobId: Int, creatorId: Int, prev: Option<Int>,
): Result<Int, DbError> => {
  const prevVal = prev.orElse(0);
  const h = (acctId * 131 + blobId * 17 + creatorId * 7 + prevVal * 3 + 1) % modBase;
  return h < 0 ? err({ tag: "invalidVersion", code: h }) : ok(h);
};

const versionInsertQuery = (v: VersionRow): QueryPlan => ({
  kind: 1,
  targetId: v.id,
  payloadHash: (v.userAccountId + v.blobId + v.creatorId + v.previousId.orElse(0)) % modBase,
});

const execWithin = (q: QueryPlan, tx: Tx): IO<Int, DbError, never> =>
  pure((q.kind * 19 + q.targetId + q.payloadHash + tx.token) % modBase);

const uuidV1 = (streamId: Int): Int => (streamId * 48271 + 101) % modBase;

const selfCreateQuery = (
  idOrPath: string, row: FileRow,
): IO<QueryPlan, DbError, never> =>
  pure({
    kind: 2,
    targetId: row.id,
    payloadHash: (row.userAccountId + row.version + row.name.length() + idOrPath.length()) % modBase,
  });

const fileVersionInsertQuery = (fv: FileVersionRow): QueryPlan => ({
  kind: 3,
  targetId: fv.fileId,
  payloadHash: (fv.fileId * 3 + fv.versionId) % modBase,
});

const fileWhereUpdateQuery = (fileId: Int, versionId: Int): QueryPlan => ({
  kind: 4,
  targetId: fileId,
  payloadHash: (fileId + versionId * 5) % modBase,
});

const execUpdateWithin = (q: QueryPlan, tx: Tx, streamId: Int): IO<Int, DbError, never> =>
  streamId % 97 === 96
    ? fail({ tag: "conflict", fileId: q.targetId })
    : execWithin(q, tx);

const txCommit = (tx: Tx, acc: Int): IO<Int, DbError, never> =>
  pure((tx.txId * 7 + acc) % modBase);

const txRollback = (tx: Tx, e: DbError): IO<Int, never, never> =>
  pure(match(e, {
    invalidVersion: (v) => (tx.txId + v.code) % modBase,
    conflict: (c) => (tx.txId + c.fileId) % modBase,
  }));

const resolveFile = (
  fileOpt: Option<FileRow>,
  idOrPath: string,
  versionId: Int,
  streamId: Int,
  tx: Tx,
): IO<{ readonly fileId: Int; readonly hash: Int; readonly createdNew: boolean }, DbError, never> =>
  match(fileOpt, {
    some: (found) => pure({ fileId: found.value.id, hash: found.value.version, createdNew: false }),
    none: () => Do(function* () {
      const splitPath = idOrPath.split("/");
      const fileName = splitPath.last().orElse(idOrPath);
      const fileId = uuidV1(streamId);
      const q = yield* selfCreateQuery(idOrPath, {
        id: fileId,
        userAccountId: userAccountId,
        name: fileName,
        version: versionId,
      });
      const h = yield* execWithin(q, tx);
      return { fileId: fileId, hash: h, createdNew: true };
    }),
  });

// Exact Doxbee transactional pipeline with try/catch -> attempt() + txRollback().
const doxbee = (streamId: Int, idOrPath: string): IO<Result<TxOutcome, Int>, never, never> => {
  const blob = blobManagerCreate(defaultAccount);
  const tx = dbBegin(streamId);
  const work: IO<TxOutcome, DbError, never> = Do(function* () {
    const blobId = yield* blobPut(blob, streamId);
    const fileOpt = yield* byUuidOrPathGet(idOrPath, streamId);
    const previousId: Option<Int> = match(fileOpt, {
      some: (f) => some(f.value.version),
      none: () => none(),
    });
    const versionId = yield* createVersionHash(userAccountId, blobId, userAccountId, previousId);
    const version: VersionRow = {
      id: versionId,
      userAccountId: userAccountId,
      blobId: blobId,
      creatorId: userAccountId,
      previousId: previousId,
    };
    const h1 = yield* execWithin(versionInsertQuery(version), tx);
    const resolved = yield* resolveFile(fileOpt, idOrPath, versionId, streamId, tx);
    const h2 = yield* execWithin(
      fileVersionInsertQuery({ fileId: resolved.fileId, versionId: versionId }),
      tx,
    );
    const h3 = yield* execUpdateWithin(
      fileWhereUpdateQuery(resolved.fileId, versionId),
      tx,
      streamId,
    );
    const commitCode = yield* txCommit(tx, (h1 + resolved.hash + h2 + h3) % modBase);
    return {
      fileId: resolved.fileId,
      versionId: versionId,
      commitCode: commitCode,
      createdNew: resolved.createdNew,
    };
  });
  return work.attempt().andThen((res) => match(res, {
    ok: (v) => pure(ok<TxOutcome, Int>(v.value)),
    err: (e) => txRollback(tx, e.error).map((code) => err<Int, TxOutcome>(code)),
  }));
};

const pathFor = (i: Int): string => i % 2 === 0 ? "foo" : "uploads/docs/foo";

const combineStats = (a: BatchStats, b: BatchStats): BatchStats => ({
  committed: a.committed + b.committed,
  rolledBack: a.rolledBack + b.rolledBack,
  created: a.created + b.created,
  updated: a.updated + b.updated,
  checksum: (a.checksum + b.checksum) % modBase,
});

const emptyStats: BatchStats = {
  committed: 0,
  rolledBack: 0,
  created: 0,
  updated: 0,
  checksum: 0,
};

const summarize = (results: List<Result<TxOutcome, Int>>): BatchStats =>
  results.fold(emptyStats, (acc, r) => match(r, {
    ok: (o) => ({
      committed: acc.committed + 1,
      rolledBack: acc.rolledBack,
      created: o.value.createdNew ? acc.created + 1 : acc.created,
      updated: o.value.createdNew ? acc.updated : acc.updated + 1,
      checksum: (acc.checksum + o.value.commitCode + o.value.versionId) % modBase,
    }),
    err: (e) => ({
      committed: acc.committed,
      rolledBack: acc.rolledBack + 1,
      created: acc.created,
      updated: acc.updated,
      checksum: (acc.checksum + e.error) % modBase,
    }),
  }));

const runBatch = (from: Int, to: Int): IO<BatchStats, never, never> =>
  forEach(range(from, to), (i) => doxbee(i, pathFor(i))).map(summarize);

const runIteration = (): IO<BatchStats, never, "task"> =>
  parallel(range(0, 4), (shard) => runBatch(shard * (txPerIter / 4), (shard + 1) * (txPerIter / 4)))
    .map((parts) => parts.fold(emptyStats, combineStats));

const runIterations = (left: Int, acc: BatchStats): IO<BatchStats, never, "task"> =>
  left <= 0
    ? pure(acc)
    : Do(function* () {
        const s = yield* runIteration();
        return yield* runIterations(left - 1, combineStats(acc, s));
      });

export const main: Main = Do(function* () {
  const s = yield* runIterations(iterations, emptyStats);
  yield* print(
    `committed=${s.committed.show()} rolledBack=${s.rolledBack.show()} created=${s.created.show()} updated=${s.updated.show()} checksum=${s.checksum.show()}`,
  );
  return unit;
});
