package main

import (
	"fmt"
	"strconv"
	"strings"
)

const modVal int64 = 1048573

type instr struct {
	op   int64
	dst  int64
	src1 int64
	src2 int64
	imm  int64
}

type vmState struct {
	regs  [8]int64
	pc    int64
	acc   int64
	steps int64
	flags int64
	skips int64
}

type optInt struct {
	val int64
	ok  bool
}

type absSet struct {
	lo   int64
	hi   int64
	size int // 1 or 2
}

func normMod(x int64) int64 {
	r := x % modVal
	if r < 0 {
		r += modVal
	}
	return r
}

func aluEval(op, a, b, imm int64) int64 {
	switch op {
	case 0:
		return normMod(imm)
	case 1:
		return normMod(a + b)
	case 2:
		return normMod(a - b)
	case 3:
		return normMod(a * b)
	case 4:
		return normMod(a + imm)
	case 5:
		return normMod(a ^ b)
	case 6:
		return a & b
	case 7:
		return normMod(a | b)
	case 8:
		return normMod((a << uint(imm%5)) & 1048575)
	case 9:
		return a >> uint(imm%5)
	case 10:
		if a < b {
			return 0
		}
		if a > b {
			return 2
		}
		return 1
	case 11:
		return a
	case 12:
		return normMod(a*3 + b + imm)
	case 13:
		return normMod(a*31 + b*17 + imm)
	case 14:
		return b
	default:
		return normMod(a + (imm % 7))
	}
}

func buildProgram(count int) []instr {
	prog := make([]instr, count)
	for i := 0; i < count; i++ {
		ii := int64(i)
		s1 := (ii*1103515245 + 12345) % 2147483647
		s2 := (s1*48271 + 7) % 2147483647
		rawOp := s1 % 16
		if ii%13 == 0 {
			rawOp = 0
		}
		prog[i] = instr{
			op:   rawOp % 16,
			dst:  s1 % 8,
			src1: (s1 / 8) % 8,
			src2: s2 % 8,
			imm:  (s2 / 8) % 4096,
		}
	}
	return prog
}

func verifyCode(prog []instr) int64 {
	var acc int64
	for i := range prog {
		ins := prog[i]
		acc = normMod(acc*3 + ins.op*17 + ins.dst*5 + ins.src1*7 + ins.src2*11 + ins.imm)
	}
	return acc
}

func runVM(prog []instr, fuel int, st vmState) vmState {
	n := int64(len(prog))
	for rem := fuel; rem > 0 && st.pc >= 0 && st.pc < n; rem-- {
		ins := prog[st.pc]
		s1 := st.regs[ins.src1]
		s2 := st.regs[ins.src2]
		res := aluEval(ins.op, s1, s2, ins.imm)
		curDst := st.regs[ins.dst]

		switch ins.op {
		case 10:
			st.flags = res
		case 11:
			if st.flags >= 1 {
				st.regs[ins.dst] = res
			}
		case 14:
			st.regs[ins.dst] = s1
			st.regs[ins.src1] = curDst
		case 12, 15:
			// no register write
		default:
			st.regs[ins.dst] = res
		}

		if ins.op == 12 {
			st.acc = normMod(st.acc + s1*(ins.dst+1) + res)
		} else {
			st.acc = normMod(st.acc + (res % 97))
		}

		if ins.op == 15 && s1%5 == 0 {
			st.pc += 2
			st.skips++
		} else {
			st.pc++
		}
		st.steps++
	}
	return st
}

func runConstPass(prog []instr, regs [8]optInt, knownHits, foldedSum int64) ([8]optInt, int64, int64) {
	for i := range prog {
		ins := prog[i]
		o1 := regs[ins.src1]
		o2 := regs[ins.src2]
		var computed optInt
		if ins.op == 0 {
			computed = optInt{val: normMod(ins.imm), ok: true}
		} else if ins.op != 11 && ins.op != 15 && o1.ok && o2.ok {
			computed = optInt{val: aluEval(ins.op, o1.val, o2.val, ins.imm), ok: true}
		}

		if ins.op == 14 {
			tmp := regs[ins.dst]
			regs[ins.dst] = o1
			regs[ins.src1] = tmp
		} else if ins.op != 10 && ins.op != 12 && ins.op != 15 {
			regs[ins.dst] = computed
		}

		if computed.ok {
			knownHits++
			foldedSum = normMod(foldedSum + computed.val)
		}
	}
	return regs, knownHits, foldedSum
}

func compactPair(a, b absSet) absSet {
	lo := a.lo
	if b.lo < lo {
		lo = b.lo
	}
	hi := a.hi
	if b.hi > hi {
		hi = b.hi
	}
	if lo == hi {
		return absSet{lo: lo, hi: lo, size: 1}
	}
	return absSet{lo: lo, hi: hi, size: 2}
}

func runAbsPass(prog []instr, regs [8]absSet, branchTotal, spreadSum int64) ([8]absSet, int64, int64) {
	var vals1 [2]int64
	var vals2 [2]int64
	for i := range prog {
		ins := prog[i]
		l1 := regs[ins.src1]
		l2 := regs[ins.src2]

		var compacted absSet
		var rawLen int64
		if ins.op == 0 {
			v := normMod(ins.imm)
			compacted = absSet{lo: v, hi: v, size: 1}
			rawLen = 1
		} else {
			vals1[0] = l1.lo
			vals1[1] = l1.hi
			vals2[0] = l2.lo
			vals2[1] = l2.hi
			first := true
			var lo, hi int64
			for j := 0; j < l1.size; j++ {
				for k := 0; k < l2.size; k++ {
					v := aluEval(ins.op, vals1[j], vals2[k], ins.imm)
					if first {
						lo, hi = v, v
						first = false
					} else {
						if v < lo {
							lo = v
						}
						if v > hi {
							hi = v
						}
					}
					rawLen++
				}
			}
			if lo == hi {
				compacted = absSet{lo: lo, hi: lo, size: 1}
			} else {
				compacted = absSet{lo: lo, hi: hi, size: 2}
			}
		}

		if ins.op == 11 {
			regs[ins.dst] = compactPair(regs[ins.dst], compacted)
		} else if ins.op != 10 && ins.op != 12 && ins.op != 15 {
			regs[ins.dst] = compacted
		}

		branchTotal += rawLen
		spreadSum = normMod(spreadSum + (compacted.hi - compacted.lo))
	}
	return regs, branchTotal, spreadSum
}

func foldMix(a, b, c int64) int64 {
	return normMod(a*7 + b*13 + c*19)
}

func main() {
	const count = 25000
	prog := buildProgram(count)
	codeDigest := verifyCode(prog)

	vm := vmState{
		regs:  [8]int64{3, 17, 41, 89, 131, 257, 521, 1031},
		flags: 1,
	}
	for epochsLeft := int64(4); epochsLeft > 0; epochsLeft-- {
		vm.regs[epochsLeft%8] = normMod(vm.regs[0] + vm.acc + epochsLeft*17)
		vm.pc = 0
		vm = runVM(prog, count, vm)
	}

	mixState := foldMix(vm.regs[0], vm.regs[3], vm.regs[7])
	mixOpt := foldMix(vm.regs[1], vm.regs[4], vm.regs[6])
	var mixList int64
	for _, a := range [2]int64{vm.regs[0], vm.regs[2]} {
		for _, c := range [2]int64{1, 3} {
			mixList += foldMix(a, vm.regs[5], c)
		}
	}

	cRegs := [8]optInt{
		{3, true}, {17, true}, {0, false}, {89, true},
		{0, false}, {257, true}, {0, false}, {1031, true},
	}
	var knownHits, foldedSum int64
	for epochsLeft := int64(4); epochsLeft > 0; epochsLeft-- {
		cRegs[epochsLeft%8] = optInt{val: normMod(epochsLeft*31 + 7), ok: true}
		cRegs, knownHits, foldedSum = runConstPass(prog, cRegs, knownHits, foldedSum)
	}

	aRegs := [8]absSet{
		{3, 7, 2}, {17, 17, 1}, {41, 45, 2}, {89, 89, 1},
		{131, 131, 1}, {257, 260, 2}, {521, 521, 1}, {1031, 1031, 1},
	}
	var branchTotal, spreadSum int64
	for epochsLeft := int64(4); epochsLeft > 0; epochsLeft-- {
		lo := epochsLeft * 11
		aRegs[epochsLeft%8] = absSet{lo: lo, hi: lo + 5, size: 2}
		aRegs, branchTotal, spreadSum = runAbsPass(prog, aRegs, branchTotal, spreadSum)
	}

	var regSum int64
	var regParts [8]string
	for i := 0; i < 8; i++ {
		regSum += vm.regs[i]
		regParts[i] = strconv.FormatInt(vm.regs[i], 10)
	}

	fmt.Printf("vm instrs=%d steps=%d pc=%d skips=%d acc=%d sum=%d digest=%d regs=[%s]\n",
		count, vm.steps, vm.pc, vm.skips, vm.acc, regSum, codeDigest, strings.Join(regParts[:], ","))
	fmt.Printf("const hits=%d folded=%d\n", knownHits, foldedSum)
	fmt.Printf("abs branches=%d spread=%d\n", branchTotal, spreadSum)
	fmt.Printf("hkt mixState=%d mixOpt=%d mixList=%d\n", mixState, mixOpt, mixList)
}
