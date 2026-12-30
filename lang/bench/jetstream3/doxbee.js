// JetStream 3.0 doxbee-async / doxbee-promise twin in standalone JavaScript.
"use strict";

const USER_ACCOUNT_ID = 1;
const DEFAULT_ACCOUNT = { id: 1, bucket: 17 };
const MOD = 1000000007;
const TX_PER_ITER = 10000;
const ITERATIONS = 45;

class BlobStore {
  constructor(bucket) { this.bucket = bucket; }
  async put(streamId) {
    return (streamId * 31 + this.bucket * 13 + 7) % MOD;
  }
}

class BlobManager {
  create(acct) { return new BlobStore(acct.bucket); }
}

class Transaction {
  constructor(streamId) {
    this.txId = streamId + 1;
    this.token = (streamId * 17 + 23) % MOD;
  }
  async commit(acc) {
    return (this.txId * 7 + acc) % MOD;
  }
  async rollback(err) {
    return (this.txId + (err.tag === "conflict" ? err.fileId : err.code)) % MOD;
  }
}

class Db {
  begin(streamId) { return new Transaction(streamId); }
}

class Queryish {
  constructor(kind, targetId, payloadHash, streamId) {
    this.kind = kind;
    this.targetId = targetId;
    this.payloadHash = payloadHash;
    this.streamId = streamId;
  }
  async execWithin(tx) {
    return (this.kind * 19 + this.targetId + this.payloadHash + tx.token) % MOD;
  }
  async execUpdateWithin(tx) {
    if (this.streamId % 97 === 96) {
      throw { tag: "conflict", fileId: this.targetId };
    }
    return this.execWithin(tx);
  }
}

const blobManager = new BlobManager();
const db = new Db();

const uuid = {
  v1(streamId) { return (streamId * 48271 + 101) % MOD; },
};

const self = {
  byUuidOrPath(idOrPath, streamId) {
    return {
      async get() {
        if (streamId % 11 === 0) {
          return {
            id: streamId + 50000,
            userAccountId: USER_ACCOUNT_ID,
            name: idOrPath,
            version: (streamId * 7 + 3) % MOD,
          };
        }
        return null;
      },
    };
  },
  async createQuery(idOrPath, row) {
    return new Queryish(
      2,
      row.id,
      (row.userAccountId + row.version + row.name.length + idOrPath.length) % MOD,
      0,
    );
  },
};

const Version = {
  createHash(v) {
    const prevVal = v.previousId === null ? 0 : v.previousId;
    const h = (v.userAccountId * 131 + v.blobId * 17 + v.creatorId * 7 + prevVal * 3 + 1) % MOD;
    if (h < 0) throw { tag: "invalidVersion", code: h };
    return h;
  },
  insert(v) {
    const prevVal = v.previousId === null ? 0 : v.previousId;
    return new Queryish(1, v.id, (v.userAccountId + v.blobId + v.creatorId + prevVal) % MOD, 0);
  },
};

const FileVersion = {
  insert(fv) {
    return new Queryish(3, fv.fileId, (fv.fileId * 3 + fv.versionId) % MOD, 0);
  },
};

const File = {
  whereUpdate(where, update, streamId) {
    return new Queryish(4, where.id, (where.id + update.version * 5) % MOD, streamId);
  },
};

async function doxbee(streamId, idOrPath) {
  const blob = blobManager.create(DEFAULT_ACCOUNT);
  const tx = db.begin(streamId);

  try {
    const blobId = await blob.put(streamId);
    const file = await self.byUuidOrPath(idOrPath, streamId).get();
    const previousId = file ? file.version : null;
    const version = {
      userAccountId: USER_ACCOUNT_ID,
      blobId,
      creatorId: USER_ACCOUNT_ID,
      previousId,
    };
    version.id = Version.createHash(version);
    const h1 = await Version.insert(version).execWithin(tx);

    let fileId;
    let resolvedHash;
    let createdNew;
    if (!file) {
      const splitPath = idOrPath.split("/");
      const fileName = splitPath[splitPath.length - 1];
      fileId = uuid.v1(streamId);
      const q = await self.createQuery(idOrPath, {
        id: fileId,
        userAccountId: USER_ACCOUNT_ID,
        name: fileName,
        version: version.id,
      });
      resolvedHash = await q.execWithin(tx);
      createdNew = true;
    } else {
      fileId = file.id;
      resolvedHash = file.version;
      createdNew = false;
    }

    const h2 = await FileVersion.insert({ fileId, versionId: version.id }).execWithin(tx);
    const h3 = await File.whereUpdate({ id: fileId }, { version: version.id }, streamId).execUpdateWithin(tx);
    const commitCode = await tx.commit((h1 + resolvedHash + h2 + h3) % MOD);
    return { ok: true, fileId, versionId: version.id, commitCode, createdNew };
  } catch (err) {
    const code = await tx.rollback(err);
    return { ok: false, code };
  }
}

(async () => {
  let committed = 0;
  let rolledBack = 0;
  let created = 0;
  let updated = 0;
  let checksum = 0;

  for (let iter = 0; iter < ITERATIONS; iter++) {
    const promises = new Array(TX_PER_ITER);
    for (let i = 0; i < TX_PER_ITER; i++) {
      promises[i] = doxbee(i, i % 2 === 0 ? "foo" : "uploads/docs/foo");
    }
    const results = await Promise.all(promises);
    for (const r of results) {
      if (r.ok) {
        committed++;
        if (r.createdNew) created++;
        else updated++;
        checksum = (checksum + r.commitCode + r.versionId) % MOD;
      } else {
        rolledBack++;
        checksum = (checksum + r.code) % MOD;
      }
    }
  }

  console.log(`committed=${committed} rolledBack=${rolledBack} created=${created} updated=${updated} checksum=${checksum}`);
})();
