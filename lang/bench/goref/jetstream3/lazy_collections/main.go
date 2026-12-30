package main

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

const (
	modBase    = 1000000007
	alphabet   = "abcdefghijklmnopqrstuvwxyz"
	iterations = 25
)

type btree struct {
	value int
	left  *btree
	right *btree
}

func leaf(v int) *btree               { return &btree{value: v} }
func leftNode(v int, l *btree) *btree { return &btree{value: v, left: l} }
func node(v int, l, r *btree) *btree  { return &btree{value: v, left: l, right: r} }

// Exact 26-node binary tree from JetStream 3.0 lazy-collections.js.
var binaryRoot = node(
	0,
	leftNode(
		1,
		node(
			2,
			node(
				4,
				leftNode(6, leaf(10)),
				leftNode(7, leftNode(3, leaf(25))),
			),
			node(
				5,
				leaf(8),
				leftNode(9, leftNode(11, leaf(24))),
			),
		),
	),
	leftNode(
		12,
		node(
			13,
			node(
				20,
				leftNode(15, leftNode(14, leftNode(22, leaf(23)))),
				leaf(21),
			),
			node(
				19,
				leaf(16),
				leftNode(18, leaf(17)),
			),
		),
	),
)

// O(n) trial division over [2..n-1] matching JetStream 3.0 lazy-collections isPrime.
func isPrime(n uint32) bool {
	if n < 2 {
		return false
	}
	for d := uint32(2); d < n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

// Exact arbitrary-precision unsigned integer (base 2^64, LSB first).
func bigMulAppend(arena []uint64, src []uint64, m uint64) ([]uint64, []uint64) {
	start := len(arena)
	var carry uint64
	for _, limb := range src {
		hi, lo := bits.Mul64(limb, m)
		lo, c := bits.Add64(lo, carry, 0)
		arena = append(arena, lo)
		carry = hi + c
	}
	if carry != 0 {
		arena = append(arena, carry)
	}
	return arena, arena[start:len(arena):len(arena)]
}

func bigMod(limbs []uint64) int64 {
	var rem uint64
	for i := len(limbs) - 1; i >= 0; i-- {
		_, rem = bits.Div64(rem, limbs[i], modBase)
	}
	return int64(rem)
}

func preorder(t *btree, out []int) []int {
	if t == nil {
		return out
	}
	out = append(out, t.value)
	out = preorder(t.left, out)
	out = preorder(t.right, out)
	return out
}

type runResult struct {
	totalLength int
	checksum    int64
	letters     string
	primesMatch bool
}

func runOne() runResult {
	// 1. example: range(0, 10_000_000) -> 3 filters -> takeWhile(< 1000)
	example := make([]int, 0, 4)
	for x := 0; x <= 10_000_000; x++ {
		if x%100 == 0 && x%4 == 0 && x%400 == 0 {
			if x >= 1000 {
				break
			}
			example = append(example, x)
		}
	}

	// 2. factorials: exact BigInt factorial() -> chunk(3) -> flatten() -> take(100)
	// chunk(3) produces 34 chunks of 3 (1!..102!) before take(100) truncates the flattened stream.
	var limbBuf [1024]uint64
	limbBuf[0] = 1
	limbArena := limbBuf[:1]
	curFact := limbArena[:1:1]
	var factChunks [34][3][]uint64
	factN := uint64(1)
	for c := 0; c < 34; c++ {
		for k := 0; k < 3; k++ {
			if factN == 1 {
				factChunks[c][k] = curFact
			} else {
				limbArena, curFact = bigMulAppend(limbArena, curFact, factN)
				factChunks[c][k] = curFact
			}
			factN++
		}
	}
	factorials := make([][]uint64, 0, 100)
	for c := 0; c < 34 && len(factorials) < 100; c++ {
		for k := 0; k < 3 && len(factorials) < 100; k++ {
			factorials = append(factorials, factChunks[c][k])
		}
	}

	// 3. doubleFibonaccis: fibonacci() -> take(78) -> windows(3) -> flatten & *2 -> unique()
	var fibWin [3]int64
	winLen := 0
	var a, b int64 = 0, 1
	seenFib := make(map[int64]struct{}, 80)
	doubleFibonaccis := make([]int64, 0, 80)
	for i := 0; i < 78; i++ {
		val := a
		a, b = b, a+b
		if winLen < 3 {
			fibWin[winLen] = val
			winLen++
		} else {
			fibWin[0], fibWin[1], fibWin[2] = fibWin[1], fibWin[2], val
		}
		if winLen == 3 {
			for k := 0; k < 3; k++ {
				d := fibWin[k] * 2
				if _, ok := seenFib[d]; !ok {
					seenFib[d] = struct{}{}
					doubleFibonaccis = append(doubleFibonaccis, d)
				}
			}
		}
	}

	// 4. mersennePrimes: naturalNumbers() -> 2^(x+1)-1 -> filter(isPrime) -> take(5)
	mersennePrimes := make([]uint32, 0, 5)
	for x := uint(1); len(mersennePrimes) < 5; x++ {
		m := (uint32(1) << (x + 1)) - 1
		if isPrime(m) {
			mersennePrimes = append(mersennePrimes, m)
		}
	}

	// 5. primes: naturalNumbers() -> filter(isPrime) -> take(150)
	primes := make([]uint32, 0, 150)
	for x := uint32(1); len(primes) < 150; x++ {
		if isPrime(x) {
			primes = append(primes, x)
		}
	}

	// 6. powersOfTwo (squares x^2): powers(1, 2) -> chunk(2) -> flatten() -> take(100)
	var sqChunks [50][2]int
	sqN := 1
	for c := 0; c < 50; c++ {
		sqChunks[c][0] = sqN * sqN
		sqN++
		sqChunks[c][1] = sqN * sqN
		sqN++
	}
	powersOfTwo := make([]int, 0, 100)
	for c := 0; c < 50; c++ {
		powersOfTwo = append(powersOfTwo, sqChunks[c][0], sqChunks[c][1])
	}

	// 7. primeFactors: naturalNumbers() -> flatMap(factors) -> filter(isPrime) -> unique() -> take(150)
	seenPF := make(map[uint32]struct{}, 150)
	primeFactors := make([]uint32, 0, 150)
	for n := uint32(1); len(primeFactors) < 150; n++ {
		for d := uint32(1); d <= n; d++ {
			if n%d == 0 && isPrime(d) {
				if _, ok := seenPF[d]; !ok {
					seenPF[d] = struct{}{}
					primeFactors = append(primeFactors, d)
					if len(primeFactors) == 150 {
						break
					}
				}
			}
		}
	}

	// 8. fizzbuzz: naturalNumbers() -> fizzbuzz map -> take(100)
	fizzbuzz := make([]string, 100)
	for x := 1; x <= 100; x++ {
		switch {
		case x%15 == 0:
			fizzbuzz[x-1] = "fizzbuzz"
		case x%5 == 0:
			fizzbuzz[x-1] = "buzz"
		case x%3 == 0:
			fizzbuzz[x-1] = "fizz"
		default:
			fizzbuzz[x-1] = strconv.Itoa(x)
		}
	}

	// 9. binaryTree: preorder -> flatMap(factors) -> windows(4) -> flatten -> letters -> unique
	nodes := preorder(binaryRoot, make([]int, 0, 26))
	var treeWin [4]int
	treeWinLen := 0
	seenLetters := make(map[string]struct{}, 26)
	binaryTree := make([]string, 0, 26)
	for _, n := range nodes {
		if n < 1 {
			continue
		}
		for d := 1; d <= n; d++ {
			if n%d != 0 {
				continue
			}
			if treeWinLen < 4 {
				treeWin[treeWinLen] = d
				treeWinLen++
			} else {
				treeWin[0], treeWin[1], treeWin[2], treeWin[3] = treeWin[1], treeWin[2], treeWin[3], d
			}
			if treeWinLen == 4 {
				for k := 0; k < 4; k++ {
					ch := alphabet[treeWin[k] : treeWin[k]+1]
					if _, ok := seenLetters[ch]; !ok {
						seenLetters[ch] = struct{}{}
						binaryTree = append(binaryTree, ch)
					}
				}
			}
		}
	}

	primesMatch := len(primes) == len(primeFactors)
	if primesMatch {
		for i := range primes {
			if primes[i] != primeFactors[i] {
				primesMatch = false
				break
			}
		}
	}

	totalLength := len(example) +
		len(factorials) +
		len(doubleFibonaccis) +
		len(mersennePrimes) +
		len(primes) +
		len(powersOfTwo) +
		len(primeFactors) +
		len(fizzbuzz) +
		len(binaryTree)

	var c1, c2, c3, c4, c5, c6, c7, c8 int64
	for _, x := range example {
		c1 = (c1 + int64(x)) % modBase
	}
	for _, x := range factorials {
		c2 = (c2 + bigMod(x)) % modBase
	}
	for _, x := range doubleFibonaccis {
		c3 = (c3 + (x % modBase)) % modBase
	}
	for _, x := range mersennePrimes {
		c4 = (c4 + int64(x)) % modBase
	}
	for _, x := range primes {
		c5 = (c5 + int64(x)) % modBase
	}
	for _, x := range powersOfTwo {
		c6 = (c6 + int64(x)) % modBase
	}
	for _, x := range primeFactors {
		c7 = (c7 + int64(x)) % modBase
	}
	for _, s := range fizzbuzz {
		c8 = (c8*31 + int64(len(s))) % modBase
	}
	checksum := (c1 + c2 + c3 + c4 + c5 + c6 + c7 + c8) % modBase

	return runResult{
		totalLength: totalLength,
		checksum:    checksum,
		letters:     strings.Join(binaryTree, ""),
		primesMatch: primesMatch,
	}
}

func main() {
	sumLen := 0
	var checksum int64
	letters := ""
	ok := true

	for i := 0; i < iterations; i++ {
		r := runOne()
		sumLen += r.totalLength
		checksum = (checksum + r.checksum) % modBase
		letters = r.letters
		ok = ok && r.primesMatch && r.totalLength == 710
	}

	fmt.Printf("len=%d checksum=%d letters=%s valid=%t\n", sumLen, checksum, letters, ok)
}
