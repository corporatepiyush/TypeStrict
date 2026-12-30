// JavaScript twin for hkt_monad_stack:
// 8-register, 16-opcode mini bytecode VM (25,000 instructions, 4 epochs),
// bytecode digest verifier, constant-propagation pass, multi-value abstract
// interpretation pass, and cross-monad HKT mix checks.

const MOD = 1048573;
const normMod = (x) => {
  const r = x % MOD;
  return r < 0 ? r + MOD : r;
};

const aluEval = (op, a, b, imm) => {
  switch (op) {
    case 0: return normMod(imm);
    case 1: return normMod(a + b);
    case 2: return normMod(a - b);
    case 3: return normMod(a * b);
    case 4: return normMod(a + imm);
    case 5: return normMod(a ^ b);
    case 6: return a & b;
    case 7: return normMod(a | b);
    case 8: return normMod((a << (imm % 5)) & 1048575);
    case 9: return a >> (imm % 5);
    case 10: return a < b ? 0 : a > b ? 2 : 1;
    case 11: return a;
    case 12: return normMod(a * 3 + b + imm);
    case 13: return normMod(a * 31 + b * 17 + imm);
    case 14: return b;
    default: return normMod(a + (imm % 7));
  }
};

const buildProgram = (count) => {
  const prog = new Array(count);
  for (let i = 0; i < count; i++) {
    const s1 = (i * 1103515245 + 12345) % 2147483647;
    const s2 = (s1 * 48271 + 7) % 2147483647;
    const rawOp = (i % 13 === 0) ? 0 : (s1 % 16);
    prog[i] = {
      op: rawOp % 16,
      dst: s1 % 8,
      src1: Math.trunc(s1 / 8) % 8,
      src2: s2 % 8,
      imm: Math.trunc(s2 / 8) % 4096,
    };
  }
  return prog;
};

const verifyCode = (prog) => {
  let acc = 0;
  for (let i = 0; i < prog.length; i++) {
    const ins = prog[i];
    acc = normMod(acc * 3 + ins.op * 17 + ins.dst * 5 + ins.src1 * 7 + ins.src2 * 11 + ins.imm);
  }
  return acc;
};

const runVM = (prog, fuel, state) => {
  const regs = state.regs.slice();
  let pc = state.pc;
  let acc = state.acc;
  let steps = state.steps;
  let flags = state.flags;
  let skips = state.skips;
  const n = prog.length;

  for (let rem = fuel; rem > 0 && pc >= 0 && pc < n; rem--) {
    const instr = prog[pc];
    const s1 = regs[instr.src1];
    const s2 = regs[instr.src2];
    const res = aluEval(instr.op, s1, s2, instr.imm);
    const curDst = regs[instr.dst];

    if (instr.op === 10) {
      flags = res;
    } else if (instr.op === 11) {
      if (flags >= 1) regs[instr.dst] = res;
    } else if (instr.op === 14) {
      regs[instr.dst] = s1;
      regs[instr.src1] = curDst;
    } else if (instr.op !== 12 && instr.op !== 15) {
      regs[instr.dst] = res;
    }

    if (instr.op === 12) {
      acc = normMod(acc + s1 * (instr.dst + 1) + res);
    } else {
      acc = normMod(acc + (res % 97));
    }

    const didSkip = instr.op === 15 && (s1 % 5 === 0);
    pc += didSkip ? 2 : 1;
    if (didSkip) skips++;
    steps++;
  }
  return { regs, pc, acc, steps, flags, skips };
};

const runConstPass = (prog, st) => {
  const regs = st.regs.slice();
  let knownHits = st.knownHits;
  let foldedSum = st.foldedSum;

  for (let i = 0; i < prog.length; i++) {
    const instr = prog[i];
    const o1 = regs[instr.src1];
    const o2 = regs[instr.src2];
    let computed;
    if (instr.op === 0) {
      computed = normMod(instr.imm);
    } else if (instr.op === 11 || instr.op === 15) {
      computed = null;
    } else if (o1 !== null && o2 !== null) {
      computed = aluEval(instr.op, o1, o2, instr.imm);
    } else {
      computed = null;
    }

    if (instr.op === 14) {
      const tmp = regs[instr.dst];
      regs[instr.dst] = o1;
      regs[instr.src1] = tmp;
    } else if (instr.op !== 10 && instr.op !== 12 && instr.op !== 15) {
      regs[instr.dst] = computed;
    }

    if (computed !== null) {
      knownHits++;
      foldedSum = normMod(foldedSum + computed);
    }
  }
  return { regs, knownHits, foldedSum };
};

const compactSet = (xs) => {
  if (xs.length === 0) return [0];
  let lo = xs[0];
  let hi = xs[0];
  for (let i = 1; i < xs.length; i++) {
    if (xs[i] < lo) lo = xs[i];
    if (xs[i] > hi) hi = xs[i];
  }
  return lo === hi ? [lo] : [lo, hi];
};

const runAbsPass = (prog, st) => {
  const regs = st.regs.map((x) => x.slice());
  let branchTotal = st.branchTotal;
  let spreadSum = st.spreadSum;

  for (let i = 0; i < prog.length; i++) {
    const instr = prog[i];
    const l1 = regs[instr.src1];
    const l2 = regs[instr.src2];
    let rawOut;
    if (instr.op === 0) {
      rawOut = [normMod(instr.imm)];
    } else {
      rawOut = [];
      for (let j = 0; j < l1.length; j++) {
        for (let k = 0; k < l2.length; k++) {
          rawOut.push(aluEval(instr.op, l1[j], l2[k], instr.imm));
        }
      }
    }
    const compacted = compactSet(rawOut);
    if (instr.op === 11) {
      regs[instr.dst] = compactSet(regs[instr.dst].concat(compacted));
    } else if (instr.op !== 10 && instr.op !== 12 && instr.op !== 15) {
      regs[instr.dst] = compacted;
    }
    const spread = compacted[compacted.length - 1] - compacted[0];
    branchTotal += rawOut.length;
    spreadSum = normMod(spreadSum + spread);
  }
  return { regs, branchTotal, spreadSum };
};

const foldMix = (a, b, c) => normMod(a * 7 + b * 13 + c * 19);

const count = 25000;
const program = buildProgram(count);
const codeDigest = verifyCode(program);

let vm = {
  regs: [3, 17, 41, 89, 131, 257, 521, 1031],
  pc: 0,
  acc: 0,
  steps: 0,
  flags: 1,
  skips: 0,
};
for (let epochsLeft = 4; epochsLeft > 0; epochsLeft--) {
  vm.regs[epochsLeft % 8] = normMod(vm.regs[0] + vm.acc + epochsLeft * 17);
  vm.pc = 0;
  vm = runVM(program, count, vm);
}

const mixState = foldMix(vm.regs[0], vm.regs[3], vm.regs[7]);
const mixOpt = foldMix(vm.regs[1], vm.regs[4], vm.regs[6]);
let mixList = 0;
for (const a of [vm.regs[0], vm.regs[2]]) {
  for (const b of [vm.regs[5]]) {
    for (const c of [1, 3]) {
      mixList += foldMix(a, b, c);
    }
  }
}

let cSt = {
  regs: [3, 17, null, 89, null, 257, null, 1031],
  knownHits: 0,
  foldedSum: 0,
};
for (let epochsLeft = 4; epochsLeft > 0; epochsLeft--) {
  cSt.regs[epochsLeft % 8] = normMod(epochsLeft * 31 + 7);
  cSt = runConstPass(program, cSt);
}

let aSt = {
  regs: [[3, 7], [17], [41, 45], [89], [131], [257, 260], [521], [1031]],
  branchTotal: 0,
  spreadSum: 0,
};
for (let epochsLeft = 4; epochsLeft > 0; epochsLeft--) {
  aSt.regs[epochsLeft % 8] = [epochsLeft * 11, epochsLeft * 11 + 5];
  aSt = runAbsPass(program, aSt);
}

const regSum = vm.regs.reduce((a, b) => a + b, 0);
console.log(
  `vm instrs=${count} steps=${vm.steps} pc=${vm.pc} skips=${vm.skips} acc=${vm.acc} sum=${regSum} digest=${codeDigest} regs=[${vm.regs.join(",")}]\n` +
  `const hits=${cSt.knownHits} folded=${cSt.foldedSum}\n` +
  `abs branches=${aSt.branchTotal} spread=${aSt.spreadSum}\n` +
  `hkt mixState=${mixState} mixOpt=${mixOpt} mixList=${mixList}`,
);
