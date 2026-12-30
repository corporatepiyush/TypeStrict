package main

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	initialSeed       uint32 = 49734321
	handsPerIteration        = 2000
	iterations               = 15

	royalFlushRank    = 0x900000
	straightFlushRank = 0x800000
	fourOfAKindRank   = 0x700000
	fullHouseRank     = 0x600000
	flushRank         = 0x500000
	straightRank      = 0x400000
	threeOfAKindRank  = 0x300000
	twoPairRank       = 0x200000
	pairRank          = 0x100000
)

// Official 52-card Unicode deck in exact CardDeck._newDeck order:
// Spades (1F0A*), Hearts (1F0B*), Clubs (1F0D*), Diamonds (1F0C*).
var unicodeDeck = [52]string{
	// Spades
	"\U0001f0a1", "\U0001f0a2", "\U0001f0a3", "\U0001f0a4", "\U0001f0a5",
	"\U0001f0a6", "\U0001f0a7", "\U0001f0a8", "\U0001f0a9", "\U0001f0aa",
	"\U0001f0ab", "\U0001f0ad", "\U0001f0ae",
	// Hearts
	"\U0001f0b1", "\U0001f0b2", "\U0001f0b3", "\U0001f0b4", "\U0001f0b5",
	"\U0001f0b6", "\U0001f0b7", "\U0001f0b8", "\U0001f0b9", "\U0001f0ba",
	"\U0001f0bb", "\U0001f0bd", "\U0001f0be",
	// Clubs
	"\U0001f0d1", "\U0001f0d2", "\U0001f0d3", "\U0001f0d4", "\U0001f0d5",
	"\U0001f0d6", "\U0001f0d7", "\U0001f0d8", "\U0001f0d9", "\U0001f0da",
	"\U0001f0db", "\U0001f0dd", "\U0001f0de",
	// Diamonds
	"\U0001f0c1", "\U0001f0c2", "\U0001f0c3", "\U0001f0c4", "\U0001f0c5",
	"\U0001f0c6", "\U0001f0c7", "\U0001f0c8", "\U0001f0c9", "\U0001f0ca",
	"\U0001f0cb", "\U0001f0cd", "\U0001f0ce",
}

// Exact Robert Jenkins 32-bit PRNG from JetStreamDriver.js.
func nextSeed(s uint32) uint32 {
	s = (s + 0x7ed55d16) + (s << 12)
	s = (s ^ 0xc761c23c) ^ (s >> 19)
	s = (s + 0x165667b1) + (s << 5)
	s = (s + 0xd3a2646c) ^ (s << 9)
	s = (s + 0xfd7046c5) + (s << 3)
	s = (s ^ 0xb55a4f09) ^ (s >> 16)
	return s
}

func scoreHand(c0, c1, c2, c3, c4 uint8) int {
	r0 := int(c0 & 0x0f)
	r1 := int(c1 & 0x0f)
	r2 := int(c2 & 0x0f)
	r3 := int(c3 & 0x0f)
	r4 := int(c4 & 0x0f)

	// Optimal 9-comparator sorting network (descending).
	if r0 < r1 {
		r0, r1 = r1, r0
	}
	if r3 < r4 {
		r3, r4 = r4, r3
	}
	if r2 < r4 {
		r2, r4 = r4, r2
	}
	if r2 < r3 {
		r2, r3 = r3, r2
	}
	if r1 < r4 {
		r1, r4 = r4, r1
	}
	if r0 < r3 {
		r0, r3 = r3, r0
	}
	if r0 < r2 {
		r0, r2 = r2, r0
	}
	if r1 < r3 {
		r1, r3 = r3, r1
	}
	if r1 < r2 {
		r1, r2 = r2, r1
	}

	// Adjacent rank equality mask classifies all duplicate patterns in one dispatch.
	mask := 0
	if r0 == r1 {
		mask |= 8
	}
	if r1 == r2 {
		mask |= 4
	}
	if r2 == r3 {
		mask |= 2
	}
	if r3 == r4 {
		mask |= 1
	}

	if mask == 0 {
		// All 5 ranks distinct: High Card, Straight, Flush, Straight Flush, or Royal Flush.
		isFlush := ((c0^c1)|(c1^c2)|(c2^c3)|(c3^c4))&0xf0 == 0
		q0 := r0 - ((r0 + 3) >> 4)
		q4 := r4 - ((r4 + 3) >> 4)
		isStraight := (q0-q4 == 4) || (r0 == 15 && r1 == 5 && r2 == 4 && r3 == 3 && r4 == 2)
		if isFlush {
			topTwo := (r0 << 16) | (r1 << 12)
			if isStraight {
				if r0 == 15 && r4 == 10 {
					return royalFlushRank | topTwo
				}
				return straightFlushRank | topTwo
			}
			return flushRank | topTwo
		}
		if isStraight {
			return straightRank | (r0 << 16) | (r1 << 12)
		}
		return (r0 << 16) | (r1 << 12) | (r2 << 8) | (r3 << 4) | r4
	}

	switch mask {
	case 8: // r0 == r1
		return pairRank | (r0 << 16) | (r0 << 12) | (r2 << 8) | (r3 << 4) | r4
	case 4: // r1 == r2
		return pairRank | (r1 << 16) | (r1 << 12) | (r0 << 8) | (r3 << 4) | r4
	case 2: // r2 == r3
		return pairRank | (r2 << 16) | (r2 << 12) | (r0 << 8) | (r1 << 4) | r4
	case 1: // r3 == r4
		return pairRank | (r3 << 16) | (r3 << 12) | (r0 << 8) | (r1 << 4) | r2
	case 10: // r0 == r1 && r2 == r3
		return twoPairRank | (r0 << 16) | (r0 << 12) | (r2 << 8) | (r2 << 4) | r4
	case 9: // r0 == r1 && r3 == r4
		return twoPairRank | (r0 << 16) | (r0 << 12) | (r3 << 8) | (r3 << 4) | r2
	case 5: // r1 == r2 && r3 == r4
		return twoPairRank | (r1 << 16) | (r1 << 12) | (r3 << 8) | (r3 << 4) | r0
	case 12: // r0 == r2
		return threeOfAKindRank | (r0 << 16) | (r0 << 12) | (r0 << 8) | (r3 << 4) | r4
	case 6: // r1 == r3
		return threeOfAKindRank | (r1 << 16) | (r1 << 12) | (r1 << 8) | (r0 << 4) | r4
	case 3: // r2 == r4
		return threeOfAKindRank | (r2 << 16) | (r2 << 12) | (r2 << 8) | (r0 << 4) | r1
	case 13: // r0 == r2 && r3 == r4
		return fullHouseRank | (r0 << 16) | (r0 << 12) | (r0 << 8) | (r3 << 4) | r3
	case 11: // r0 == r1 && r2 == r4
		return fullHouseRank | (r2 << 16) | (r2 << 12) | (r2 << 8) | (r0 << 4) | r0
	default: // 14, 7, 15: four of a kind
		return fourOfAKindRank | r0
	}
}

type playerState struct {
	wins   int
	counts [16]int
}

func main() {
	// Decode each U+1F0A1..U+1F0DE UTF-8 card string into packed (suit<<4 | rank),
	// mapping Ace (raw rank 1) to 0x0f.
	var baseDeck [64]uint8
	for i, s := range unicodeDeck {
		code := ((s[2] & 0x3f) << 6) | (s[3] & 0x3f)
		if code&0x0f == 1 {
			code = (code & 0xf0) | 0x0f
		}
		baseDeck[i] = code
	}

	var players [4]playerState
	var deck [64]uint8

	for iter := 0; iter < iterations; iter++ {
		seed := initialSeed
		for h := 0; h < handsPerIteration; h++ {
			deck = baseDeck
			for i := 51; i >= 0; i-- {
				seed = nextSeed(seed)
				j := ((uint64(seed) * uint64(i+1)) >> 32) & 63
				deck[i], deck[j] = deck[j], deck[i]
			}

			r0 := scoreHand(deck[0], deck[4], deck[8], deck[12], deck[16])
			r1 := scoreHand(deck[1], deck[5], deck[9], deck[13], deck[17])
			r2 := scoreHand(deck[2], deck[6], deck[10], deck[14], deck[18])
			r3 := scoreHand(deck[3], deck[7], deck[11], deck[15], deck[19])

			players[0].counts[(r0>>20)&15]++
			players[1].counts[(r1>>20)&15]++
			players[2].counts[(r2>>20)&15]++
			players[3].counts[(r3>>20)&15]++

			highest := r0
			if r1 > highest {
				highest = r1
			}
			if r2 > highest {
				highest = r2
			}
			if r3 > highest {
				highest = r3
			}
			if r0 == highest {
				players[0].wins++
			}
			if r1 == highest {
				players[1].wins++
			}
			if r2 == highest {
				players[2].wins++
			}
			if r3 == highest {
				players[3].wins++
			}
		}
	}

	expectedWins := [4]int{501, 504, 512, 483}
	expectedCounts := [4][10]int{
		{1005, 850, 84, 42, 12, 3, 4, 0, 0, 0},
		{1003, 830, 98, 51, 10, 3, 4, 1, 0, 0},
		{1010, 831, 92, 51, 9, 4, 3, 0, 0, 0},
		{1011, 837, 92, 48, 7, 4, 1, 0, 0, 0},
	}

	allValid := true
	for p := 0; p < 4; p++ {
		if players[p].wins != expectedWins[p]*iterations {
			allValid = false
		}
		for k := 0; k < 10; k++ {
			if players[p].counts[k] != expectedCounts[p][k]*iterations {
				allValid = false
			}
		}
	}

	var b strings.Builder
	for p := 0; p < 4; p++ {
		if p > 0 {
			b.WriteByte(' ')
		}
		b.WriteByte('P')
		b.WriteString(strconv.Itoa(p + 1))
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(players[p].wins))
		b.WriteByte('[')
		for k := 0; k < 10; k++ {
			if k > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.Itoa(players[p].counts[k]))
		}
		b.WriteByte(']')
	}
	fmt.Printf("%s valid=%t\n", b.String(), allValid)
}
