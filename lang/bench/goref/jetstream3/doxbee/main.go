package main

import (
	"fmt"
	"strings"
	"sync"
)

const (
	userAccountID uint64 = 1
	modBase       uint64 = 1000000007
	txPerIter            = 10000
	iterations           = 45
)

type account struct {
	id     uint64
	bucket uint64
}

var defaultAccount = account{id: 1, bucket: 17}

type blobStore struct {
	bucket uint64
}

type tx struct {
	txID  uint64
	token uint64
}

type fileRow struct {
	id            uint64
	userAccountID uint64
	name          string
	version       uint64
}

type versionRow struct {
	id            uint64
	userAccountID uint64
	blobID        uint64
	creatorID     uint64
	previousID    uint64
	hasPrevious   bool
}

type fileVersionRow struct {
	fileID    uint64
	versionID uint64
}

type queryPlan struct {
	kind        uint64
	targetID    uint64
	payloadHash uint64
}

type dbErrKind uint8

const (
	errNone dbErrKind = iota
	errInvalidVersion
	errConflict
)

type dbError struct {
	kind dbErrKind
	code uint64
}

type txOutcome struct {
	fileID       uint64
	versionID    uint64
	commitCode   uint64
	rollbackCode uint64
	createdNew   bool
	ok           bool
}

type batchStats struct {
	committed  uint64
	rolledBack uint64
	created    uint64
	updated    uint64
	checksum   uint64
}

func blobManagerCreate(acct account) blobStore {
	return blobStore{bucket: acct.bucket}
}

func blobPut(blob blobStore, streamID uint64) uint64 {
	return (streamID*31 + blob.bucket*13 + 7) % modBase
}

func dbBegin(streamID uint64) tx {
	return tx{
		txID:  streamID + 1,
		token: (streamID*17 + 23) % modBase,
	}
}

func byUUIDOrPathGet(idOrPath string, streamID uint64) (fileRow, bool) {
	if streamID%11 == 0 {
		return fileRow{
			id:            streamID + 50000,
			userAccountID: userAccountID,
			name:          idOrPath,
			version:       (streamID*7 + 3) % modBase,
		}, true
	}
	return fileRow{}, false
}

func createVersionHash(acctID, blobID, creatorID, prevVal uint64) (uint64, dbError) {
	h := int64(acctID*131+blobID*17+creatorID*7+prevVal*3+1) % int64(modBase)
	if h < 0 {
		return 0, dbError{kind: errInvalidVersion, code: uint64(h)}
	}
	return uint64(h), dbError{}
}

func versionInsertQuery(v versionRow) queryPlan {
	prevVal := uint64(0)
	if v.hasPrevious {
		prevVal = v.previousID
	}
	return queryPlan{
		kind:        1,
		targetID:    v.id,
		payloadHash: (v.userAccountID + v.blobID + v.creatorID + prevVal) % modBase,
	}
}

func execWithin(q queryPlan, t tx) uint64 {
	return (q.kind*19 + q.targetID + q.payloadHash + t.token) % modBase
}

func uuidV1(streamID uint64) uint64 {
	return (streamID*48271 + 101) % modBase
}

func selfCreateQuery(idOrPath string, row fileRow) queryPlan {
	return queryPlan{
		kind:        2,
		targetID:    row.id,
		payloadHash: (row.userAccountID + row.version + uint64(len(row.name)) + uint64(len(idOrPath))) % modBase,
	}
}

func fileVersionInsertQuery(fv fileVersionRow) queryPlan {
	return queryPlan{
		kind:        3,
		targetID:    fv.fileID,
		payloadHash: (fv.fileID*3 + fv.versionID) % modBase,
	}
}

func fileWhereUpdateQuery(fileID, versionID uint64) queryPlan {
	return queryPlan{
		kind:        4,
		targetID:    fileID,
		payloadHash: (fileID + versionID*5) % modBase,
	}
}

func execUpdateWithin(q queryPlan, t tx, streamID uint64) (uint64, dbError) {
	if streamID%97 == 96 {
		return 0, dbError{kind: errConflict, code: q.targetID}
	}
	return execWithin(q, t), dbError{}
}

func txCommit(t tx, acc uint64) uint64 {
	return (t.txID*7 + acc) % modBase
}

func txRollback(t tx, e dbError) uint64 {
	return (t.txID + e.code) % modBase
}

func doxbee(streamID uint64, idOrPath string) txOutcome {
	blob := blobManagerCreate(defaultAccount)
	t := dbBegin(streamID)

	blobID := blobPut(blob, streamID)
	file, found := byUUIDOrPathGet(idOrPath, streamID)
	prevVal := uint64(0)
	if found {
		prevVal = file.version
	}
	versionID, err := createVersionHash(userAccountID, blobID, userAccountID, prevVal)
	if err.kind != errNone {
		return txOutcome{rollbackCode: txRollback(t, err)}
	}

	version := versionRow{
		id:            versionID,
		userAccountID: userAccountID,
		blobID:        blobID,
		creatorID:     userAccountID,
		previousID:    prevVal,
		hasPrevious:   found,
	}
	h1 := execWithin(versionInsertQuery(version), t)

	var fileID, resolvedHash uint64
	var createdNew bool
	if found {
		fileID = file.id
		resolvedHash = file.version
		createdNew = false
	} else {
		fileName := idOrPath
		if idx := strings.LastIndexByte(idOrPath, '/'); idx >= 0 {
			fileName = idOrPath[idx+1:]
		}
		fileID = uuidV1(streamID)
		q := selfCreateQuery(idOrPath, fileRow{
			id:            fileID,
			userAccountID: userAccountID,
			name:          fileName,
			version:       versionID,
		})
		resolvedHash = execWithin(q, t)
		createdNew = true
	}

	h2 := execWithin(fileVersionInsertQuery(fileVersionRow{fileID: fileID, versionID: versionID}), t)
	h3, err := execUpdateWithin(fileWhereUpdateQuery(fileID, versionID), t, streamID)
	if err.kind != errNone {
		return txOutcome{rollbackCode: txRollback(t, err)}
	}

	commitCode := txCommit(t, (h1+resolvedHash+h2+h3)%modBase)
	return txOutcome{
		fileID:     fileID,
		versionID:  versionID,
		commitCode: commitCode,
		createdNew: createdNew,
		ok:         true,
	}
}

func pathFor(i uint64) string {
	if i&1 == 0 {
		return "foo"
	}
	return "uploads/docs/foo"
}

func combineStats(a, b batchStats) batchStats {
	return batchStats{
		committed:  a.committed + b.committed,
		rolledBack: a.rolledBack + b.rolledBack,
		created:    a.created + b.created,
		updated:    a.updated + b.updated,
		checksum:   (a.checksum + b.checksum) % modBase,
	}
}

func runBatch(from, to uint64) batchStats {
	var acc batchStats
	for i := from; i < to; i++ {
		r := doxbee(i, pathFor(i))
		if r.ok {
			acc.committed++
			if r.createdNew {
				acc.created++
			} else {
				acc.updated++
			}
			acc.checksum = (acc.checksum + r.commitCode + r.versionID) % modBase
		} else {
			acc.rolledBack++
			acc.checksum = (acc.checksum + r.rollbackCode) % modBase
		}
	}
	return acc
}

func runIteration() batchStats {
	const shards = 4
	const shardSize = txPerIter / shards
	var parts [shards]batchStats
	var wg sync.WaitGroup
	wg.Add(shards - 1)
	for s := 1; s < shards; s++ {
		from := uint64(s * shardSize)
		to := uint64((s + 1) * shardSize)
		go func(idx int, from, to uint64) {
			defer wg.Done()
			parts[idx] = runBatch(from, to)
		}(s, from, to)
	}
	parts[0] = runBatch(0, shardSize)
	wg.Wait()

	var total batchStats
	for i := 0; i < shards; i++ {
		total = combineStats(total, parts[i])
	}
	return total
}

func main() {
	var total batchStats
	for iter := 0; iter < iterations; iter++ {
		total = combineStats(total, runIteration())
	}
	fmt.Printf("committed=%d rolledBack=%d created=%d updated=%d checksum=%d\n",
		total.committed, total.rolledBack, total.created, total.updated, total.checksum)
}
