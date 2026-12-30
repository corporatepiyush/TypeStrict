package main

import (
	"crypto/subtle"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const modVal int64 = 1000000007

var masterKeys = [8]string{
	"clearing-k0-alpha-91",
	"clearing-k1-bravo-73",
	"clearing-k2-charlie-59",
	"clearing-k3-delta-43",
	"clearing-k4-echo-37",
	"clearing-k5-foxtrot-29",
	"clearing-k6-golf-19",
	"clearing-k7-hotel-13",
}

func masterKey(acc int64) string {
	if acc >= 0 && acc < 8 {
		return masterKeys[acc]
	}
	return masterKeys[7]
}

func mixHash(h, x int64) int64 {
	return (h*131 + x + 17) % modVal
}

func macRounds(rounds, h1, h2, salt int64) int64 {
	for r := rounds; r > 0; r-- {
		nh1 := (h1*131 + (h2 ^ (salt + r*17))) % modVal
		nh2 := (h2*73 + h1 + r*29) % modVal
		h1, h2 = nh1, nh2
		salt = (salt + 19) % 65521
	}
	return h1 ^ h2
}

func deriveMac(buf []byte, keyText string, oid, acc, amt, fee int64) []byte {
	h0 := mixHash(int64(len(keyText))*997+5381, oid)
	h1 := mixHash(h0, acc*31+amt)
	h2 := mixHash(h1, fee*73+(oid%97))
	tag1 := macRounds(1100, h1, h2, oid%997)
	tag2 := macRounds(550, tag1, h0, (acc+fee)%997)
	buf = append(buf[:0], "mac-"...)
	buf = strconv.AppendInt(buf, tag1, 10)
	buf = append(buf, '-')
	buf = strconv.AppendInt(buf, tag2%9973, 10)
	return buf
}

type ledgerState struct {
	mu            sync.Mutex
	settledCount  int64
	settledVolume int64
	feePool       int64
	rejectedCount int64
	errTotal      int64
	errMaskSum    int64
	fraudCount    int64
	checksumXor   int64
	accts         [8]int64
}

type auditState struct {
	mu       sync.Mutex
	events   int64
	checksum int64
}

type partSummary struct {
	part         int
	settled      int64
	rejected     int64
	fraud        int64
	minSettledID int64
	maxSettledID int64
}

func main() {
	var ledger ledgerState
	var audit auditState
	var summaries [4]partSummary

	var wg sync.WaitGroup
	wg.Add(4)
	for p := 0; p < 4; p++ {
		part := p
		go func() {
			defer wg.Done()
			start := int64(part * 2000)
			end := int64((part + 1) * 2000)
			var settled, rejected, fraud int64
			settledIDs := make([]int64, 0, 24)
			sigBuf := make([]byte, 0, 32)
			expBuf := make([]byte, 0, 32)

			for i := start; i < end; i++ {
				oid := i + 1
				acc := (i*7 + 3) % 8
				if i%41 == 0 {
					acc = 9
				}
				amt := int64(50) + ((i*37 + 19) % 4000)
				if i%29 == 0 {
					amt = 5
				}
				fee := int64(2) + ((i*13 + 5) % 40)
				if i%37 == 0 {
					fee = 600
				}
				if i%17 == 0 {
					sigBuf = append(sigBuf[:0], "mac-forged-"...)
					sigBuf = strconv.AppendInt(sigBuf, oid, 10)
				} else {
					kIdx := acc
					if kIdx >= 8 {
						kIdx = 0
					}
					sigBuf = deriveMac(sigBuf, masterKey(kIdx), oid, acc, amt, fee)
				}

				var errCount, errMask int64
				if !(acc >= 0 && acc < 8) {
					errCount++
					errMask |= 1
				}
				if !(amt >= 10 && amt <= 50000) {
					errCount++
					errMask |= 2
				}
				if !(fee >= 1 && fee <= 500) {
					errCount++
					errMask |= 4
				}
				if !(fee*5 <= amt) {
					errCount++
					errMask |= 8
				}

				if errCount > 0 {
					ledger.mu.Lock()
					ledger.rejectedCount++
					ledger.errTotal += errCount
					ledger.errMaskSum += errMask
					ledger.checksumXor ^= mixHash(oid*23, errMask*7+errCount)
					ledger.mu.Unlock()

					audit.mu.Lock()
					audit.events++
					audit.checksum ^= mixHash(oid, errCount*11+5)
					audit.mu.Unlock()
					rejected++
					continue
				}

				expBuf = deriveMac(expBuf, masterKey(acc), oid, acc, amt, fee)
				if subtle.ConstantTimeCompare(expBuf, sigBuf) != 1 {
					ledger.mu.Lock()
					ledger.fraudCount++
					ledger.checksumXor ^= mixHash(oid*29, acc*41+99)
					ledger.mu.Unlock()

					audit.mu.Lock()
					audit.events++
					audit.checksum ^= mixHash(oid, acc*19+7)
					audit.mu.Unlock()
					fraud++
					continue
				}

				gross := amt - fee
				net := gross - gross/20

				ledger.mu.Lock()
				ledger.settledCount++
				ledger.settledVolume += net
				ledger.feePool += fee
				ledger.accts[acc] += net
				ledger.checksumXor ^= mixHash(oid*17, net+acc*13)
				ledger.mu.Unlock()

				audit.mu.Lock()
				audit.events++
				audit.checksum ^= mixHash(oid, net+fee*3)
				audit.mu.Unlock()

				settled++
				if i%100 == 0 {
					settledIDs = append(settledIDs, oid)
				}
			}

			sort.Slice(settledIDs, func(a, b int) bool { return settledIDs[a] < settledIDs[b] })
			var minID, maxID int64
			if len(settledIDs) > 0 {
				minID = settledIDs[0]
				maxID = settledIDs[len(settledIDs)-1]
			}
			summaries[part] = partSummary{
				part:         part,
				settled:      settled,
				rejected:     rejected,
				fraud:        fraud,
				minSettledID: minID,
				maxSettledID: maxID,
			}
		}()
	}
	wg.Wait()

	var acctTotal int64
	for _, v := range ledger.accts {
		acctTotal += v
	}
	var keyAuditLen int
	for _, k := range masterKeys {
		keyAuditLen += len(k)
	}

	var partStrs [4]string
	for i, s := range summaries {
		partStrs[i] = fmt.Sprintf("p%d:s=%d,r=%d,f=%d,id=%d..%d",
			s.part, s.settled, s.rejected, s.fraud, s.minSettledID, s.maxSettledID)
	}

	fmt.Printf("ledger settled=%d volume=%d acctTotal=%d fees=%d rejected=%d errs=%d mask=%d fraud=%d\n",
		ledger.settledCount, ledger.settledVolume, acctTotal, ledger.feePool,
		ledger.rejectedCount, ledger.errTotal, ledger.errMaskSum, ledger.fraudCount)
	fmt.Printf("audit events=%d ledgerXor=%d auditXor=%d keyLen=%d\n",
		audit.events, ledger.checksumXor, audit.checksum, keyAuditLen)
	fmt.Printf("parts %s\n", strings.Join(partStrs[:], " "))
}
