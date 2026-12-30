// Haskell HKT custom monads (`OwnKind`, `StateKind`, `Do(monad, ...)`, generic `<F extends Kind>`)
// combined with Idris length-indexed vectors (`Vec<Int, 8>`, `Fin<8>`, `withVec`, `nth`, `check`,
// `get`), bounded integers (`Between<0, 15>`), and totality proofs (`Total<R>`).
// Implements a register-based bytecode VM and polymorphic static analysis passes over 25,000 instructions.

type Opcode = Between<0, 15>;
type RegFile = Vec<Int, 8>;

type Instr = {
  readonly op: Opcode;
  readonly dst: Int;
  readonly src1: Int;
  readonly src2: Int;
  readonly imm: Int;
};

type VMState = {
  readonly regs: RegFile;
  readonly pc: Int;
  readonly acc: Int;
  readonly steps: Int;
  readonly flags: Int;
  readonly skips: Int;
};

type State<A> = { readonly run: (s: VMState) => { readonly value: A; readonly next: VMState } };
interface StateKind extends OwnKind { readonly out: State<this["arg"]> }

const stateMonad: Monad<StateKind> = {
  map: (m, f) => ({
    run: (s) => {
      const r = m.run(s);
      return { value: f(r.value), next: r.next };
    },
  }),
  pure: (value) => ({ run: (s) => ({ value, next: s }) }),
  andThen: (m, f) => ({
    run: (s) => {
      const r = m.run(s);
      return f(r.value).run(r.next);
    },
  }),
};

const MOD: Positive = 1048573; // prime < 2^20; products fit safely below 2^41

const normMod = (x: Int): Int => {
  const r = x % MOD;
  return r < 0 ? r + MOD : r;
};

const setReg = (regs: RegFile, idx: Int, val: Int): RegFile => vec(
  idx === 0 ? val : regs.nth(0),
  idx === 1 ? val : regs.nth(1),
  idx === 2 ? val : regs.nth(2),
  idx === 3 ? val : regs.nth(3),
  idx === 4 ? val : regs.nth(4),
  idx === 5 ? val : regs.nth(5),
  idx === 6 ? val : regs.nth(6),
  idx === 7 ? val : regs.nth(7),
);

const setOptReg = (regs: Vec<Option<Int>, 8>, idx: Int, val: Option<Int>): Vec<Option<Int>, 8> => vec(
  idx === 0 ? val : regs.nth(0),
  idx === 1 ? val : regs.nth(1),
  idx === 2 ? val : regs.nth(2),
  idx === 3 ? val : regs.nth(3),
  idx === 4 ? val : regs.nth(4),
  idx === 5 ? val : regs.nth(5),
  idx === 6 ? val : regs.nth(6),
  idx === 7 ? val : regs.nth(7),
);

const setAbsReg = (regs: Vec<List<Int>, 8>, idx: Int, val: List<Int>): Vec<List<Int>, 8> => vec(
  idx === 0 ? val : regs.nth(0),
  idx === 1 ? val : regs.nth(1),
  idx === 2 ? val : regs.nth(2),
  idx === 3 ? val : regs.nth(3),
  idx === 4 ? val : regs.nth(4),
  idx === 5 ? val : regs.nth(5),
  idx === 6 ? val : regs.nth(6),
  idx === 7 ? val : regs.nth(7),
);

const readRegFin = (r: Fin<8>): State<Int> => ({ run: (s) => ({ value: s.regs.get(r), next: s }) });
const readRegIdx = (idx: Int): State<Int> => ({
  run: (s) => match(s.regs.check(idx), {
    some: (f) => ({ value: s.regs.get(f.value), next: s }),
    none: () => ({ value: 0, next: s }),
  }),
});
const getVMState: State<VMState> = { run: (s) => ({ value: s, next: s }) };
const putVMState = (next: VMState): State<Unit> => ({ run: (_) => ({ value: unit, next }) });

// Pure 16-opcode ALU semantics shared by concrete execution and abstract analyses.
const aluEval = (op: Opcode, a: Int, b: Int, imm: Int): Int =>
  op === 0 ? normMod(imm)
  : op === 1 ? normMod(a + b)
  : op === 2 ? normMod(a - b)
  : op === 3 ? normMod(a * b)
  : op === 4 ? normMod(a + imm)
  : op === 5 ? normMod(a.xor(b))
  : op === 6 ? a.and(b)
  : op === 7 ? normMod(a.or(b))
  : op === 8 ? normMod(a.shiftLeft(imm % 5).and(1048575))
  : op === 9 ? a.shiftRight(imm % 5)
  : op === 10 ? (a < b ? 0 : a > b ? 2 : 1)
  : op === 11 ? a
  : op === 12 ? normMod(a * 3 + b + imm)
  : op === 13 ? normMod(a * 31 + b * 17 + imm)
  : op === 14 ? b
  : normMod(a + (imm % 7));

// Generic HKT combinator polymorphic over ANY Monad<F> (stateMonad, optionMonad, listMonad).
const evalAluM = <F extends Kind>(
  m: Monad<F>,
  lhs: Apply<F, Int>,
  rhs: Apply<F, Int>,
  op: Opcode,
  imm: Int,
): Apply<F, Int> => Do(m, function* (bind) {
  const a = yield* bind(lhs);
  const b = yield* bind(rhs);
  return aluEval(op, a, b, imm);
});

const foldMixM = <F extends Kind>(
  m: Monad<F>,
  x: Apply<F, Int>,
  y: Apply<F, Int>,
  z: Apply<F, Int>,
): Apply<F, Int> => Do(m, function* (bind) {
  const a = yield* bind(x);
  const b = yield* bind(y);
  const c = yield* bind(z);
  return normMod(a * 7 + b * 13 + c * 19);
});

// Concrete VM single-instruction stepper written in `Do(stateMonad, ...)`.
const stepInstr = (instr: Instr): State<Int> => Do(stateMonad, function* (bind) {
  const st = yield* bind(getVMState);
  const s1 = match(st.regs.check(instr.src1), {
    some: (f) => readRegFin(f.value),
    none: () => readRegIdx(0),
  });
  const s2 = match(st.regs.check(instr.src2), {
    some: (f) => readRegFin(f.value),
    none: () => readRegIdx(0),
  });
  const res = yield* bind(evalAluM(stateMonad, s1, s2, instr.op, instr.imm));
  const curDst = yield* bind(readRegIdx(instr.dst));
  const curSrc1 = yield* bind(s1);
  const nextRegs =
    instr.op === 10 || instr.op === 12 || instr.op === 15 ? st.regs
    : instr.op === 11 ? (st.flags >= 1 ? setReg(st.regs, instr.dst, res) : st.regs)
    : instr.op === 14 ? setReg(setReg(st.regs, instr.dst, curSrc1), instr.src1, curDst)
    : setReg(st.regs, instr.dst, res);
  const nextFlags = instr.op === 10 ? res : st.flags;
  const nextAcc = instr.op === 12
    ? normMod(st.acc + curSrc1 * (instr.dst + 1) + res)
    : normMod(st.acc + (res % 97));
  const didSkip = instr.op === 15 && (curSrc1 % 5 === 0);
  const nextPc = didSkip ? st.pc + 2 : st.pc + 1;
  const nextSkips = didSkip ? st.skips + 1 : st.skips;
  ignore(yield* bind(putVMState({
    regs: nextRegs,
    pc: nextPc,
    acc: nextAcc,
    steps: st.steps + 1,
    flags: nextFlags,
    skips: nextSkips,
  })));
  return res;
});

// Bounded VM execution loop over a length-indexed instruction vector `Vec<Instr, N>`.
const runVM = <N extends number>(
  code: Vec<Instr, N>,
  fuel: Int,
  state: VMState,
): VMState => fuel <= 0 ? state : match(code.check(state.pc), {
  none: () => state,
  some: (pcFin) => {
    const instr = code.get(pcFin.value);
    const r = stepInstr(instr).run(state);
    return runVM(code, fuel - 1, r.next);
  },
});

// Pure Idris totality-checked (`Total<Int>`) bytecode verifier & opcode-weighted checksum
// over the length-indexed `Vec<Instr, N>` using `check` and `get`.
const verifyCodeTotal = <N extends number>(
  code: Vec<Instr, N>,
  idx: Int,
  rem: Int,
  acc: Int,
): Total<Int> => rem <= 0 ? acc : match(code.check(idx), {
  none: () => acc,
  some: (f) => {
    const ins = code.get(f.value);
    const nextAcc = normMod(acc * 3 + ins.op * 17 + ins.dst * 5 + ins.src1 * 7 + ins.src2 * 11 + ins.imm);
    return verifyCodeTotal(code, idx + 1, rem - 1, nextAcc);
  },
});

// Polymorphic static analysis pass #1: Constant Propagation using `optionMonad`.
type ConstState = {
  readonly regs: Vec<Option<Int>, 8>;
  readonly knownHits: Int;
  readonly foldedSum: Int;
};

const runConstPass = <N extends number>(
  code: Vec<Instr, N>,
  idx: Int,
  rem: Int,
  st: ConstState,
): ConstState => rem <= 0 ? st : match(code.check(idx), {
  none: () => st,
  some: (f) => {
    const instr = code.get(f.value);
    const o1 = match(st.regs.check(instr.src1), { some: (r) => st.regs.get(r.value), none: () => none<Int>() });
    const o2 = match(st.regs.check(instr.src2), { some: (r) => st.regs.get(r.value), none: () => none<Int>() });
    const computed = instr.op === 0
      ? optionMonad.pure(normMod(instr.imm))
      : instr.op === 11 || instr.op === 15
        ? none<Int>()
        : evalAluM(optionMonad, o1, o2, instr.op, instr.imm);
    const nextRegs =
      instr.op === 10 || instr.op === 12 || instr.op === 15 ? st.regs
      : instr.op === 14
        ? setOptReg(
            setOptReg(st.regs, instr.dst, o1),
            instr.src1,
            match(st.regs.check(instr.dst), { some: (r) => st.regs.get(r.value), none: () => none<Int>() }),
          )
        : setOptReg(st.regs, instr.dst, computed);
    const hit = match(computed, { some: (_) => 1, none: () => 0 });
    const add = computed.orElse(0);
    return runConstPass(code, idx + 1, rem - 1, {
      regs: nextRegs,
      knownHits: st.knownHits + hit,
      foldedSum: normMod(st.foldedSum + add),
    });
  },
});

// Compact a list of abstract values down to <= 2 representatives (min and max) to keep O(N).
const compactSet = (xs: List<Int>): List<Int> => match(xs.minimum(), {
  none: () => list(0),
  some: (lo) => match(xs.maximum(), {
    none: () => list(lo.value),
    some: (hi) => lo.value === hi.value ? list(lo.value) : list(lo.value, hi.value),
  }),
});

// Polymorphic static analysis pass #2: Multi-Value Abstract Interpretation using `listMonad`.
type AbsState = {
  readonly regs: Vec<List<Int>, 8>;
  readonly branchTotal: Int;
  readonly spreadSum: Int;
};

const runAbsPass = <N extends number>(
  code: Vec<Instr, N>,
  idx: Int,
  rem: Int,
  st: AbsState,
): AbsState => rem <= 0 ? st : match(code.check(idx), {
  none: () => st,
  some: (f) => {
    const instr = code.get(f.value);
    const l1 = match(st.regs.check(instr.src1), { some: (r) => st.regs.get(r.value), none: () => list(0) });
    const l2 = match(st.regs.check(instr.src2), { some: (r) => st.regs.get(r.value), none: () => list(0) });
    const rawOut = instr.op === 0
      ? listMonad.pure(normMod(instr.imm))
      : evalAluM(listMonad, l1, l2, instr.op, instr.imm);
    const compacted = compactSet(rawOut);
    const nextRegs =
      instr.op === 10 || instr.op === 12 || instr.op === 15 ? st.regs
      : instr.op === 11
        ? setAbsReg(st.regs, instr.dst, compactSet(
            match(st.regs.check(instr.dst), { some: (r) => st.regs.get(r.value), none: () => list(0) }).concat(compacted),
          ))
        : setAbsReg(st.regs, instr.dst, compacted);
    const spread = match(compacted.maximum(), {
      none: () => 0,
      some: (hi) => hi.value - compacted.minimum().orElse(0),
    });
    return runAbsPass(code, idx + 1, rem - 1, {
      regs: nextRegs,
      branchTotal: st.branchTotal + rawOut.len(),
      spreadSum: normMod(st.spreadSum + spread),
    });
  },
});

const toOpcode = (n: Int): Opcode => between<0, 15>(n % 16).orElse(0);

const buildProgram = (count: Natural): List<Instr> => generate(count, (i) => {
  const s1 = (i * 1103515245 + 12345) % 2147483647;
  const s2 = (s1 * 48271 + 7) % 2147483647;
  // Periodically inject LOADI (op 0) so constant propagation tracks real known windows.
  const rawOp = (i % 13 === 0) ? 0 : (s1 % 16);
  return {
    op: toOpcode(rawOp),
    dst: s1 % 8,
    src1: (s1 / 8) % 8,
    src2: s2 % 8,
    imm: (s2 / 8) % 4096,
  };
});

const sumRegs = (r: RegFile): Int =>
  r.nth(0) + r.nth(1) + r.nth(2) + r.nth(3) + r.nth(4) + r.nth(5) + r.nth(6) + r.nth(7);

const runEpochs = <N extends number>(
  code: Vec<Instr, N>,
  count: Int,
  epochsLeft: Int,
  state: VMState,
): VMState => epochsLeft <= 0 ? state : runEpochs(
  code,
  count,
  epochsLeft - 1,
  runVM(code, count, {
    regs: setReg(state.regs, epochsLeft % 8, normMod(state.regs.nth(0) + state.acc + epochsLeft * 17)),
    pc: 0,
    acc: state.acc,
    steps: state.steps,
    flags: state.flags,
    skips: state.skips,
  }),
);

const runConstEpochs = <N extends number>(
  code: Vec<Instr, N>,
  count: Int,
  epochsLeft: Int,
  st: ConstState,
): ConstState => epochsLeft <= 0 ? st : runConstEpochs(
  code,
  count,
  epochsLeft - 1,
  runConstPass(code, 0, count, {
    regs: setOptReg(st.regs, epochsLeft % 8, some(normMod(epochsLeft * 31 + 7))),
    knownHits: st.knownHits,
    foldedSum: st.foldedSum,
  }),
);

const runAbsEpochs = <N extends number>(
  code: Vec<Instr, N>,
  count: Int,
  epochsLeft: Int,
  st: AbsState,
): AbsState => epochsLeft <= 0 ? st : runAbsEpochs(
  code,
  count,
  epochsLeft - 1,
  runAbsPass(code, 0, count, {
    regs: setAbsReg(st.regs, epochsLeft % 8, list(epochsLeft * 11, epochsLeft * 11 + 5)),
    branchTotal: st.branchTotal,
    spreadSum: st.spreadSum,
  }),
);

const runAll = (): string => {
  const count: Natural = 25000;
  const program = buildProgram(count);
  const initRegs: RegFile = vec(3, 17, 41, 89, 131, 257, 521, 1031);
  const initVM: VMState = { regs: initRegs, pc: 0, acc: 0, steps: 0, flags: 1, skips: 0 };

  const codeDigest = withVec(program, (code) => verifyCodeTotal(code, 0, count, 0));
  const finalVM = withVec(program, (code) => runEpochs(code, count, 4, initVM));

  // Cross-monad polymorphic check using foldMixM on all three monads!
  const mixState = foldMixM(stateMonad, readRegIdx(0), readRegIdx(3), readRegIdx(7)).run(finalVM).value;
  const mixOpt = foldMixM(optionMonad, some(finalVM.regs.nth(1)), some(finalVM.regs.nth(4)), some(finalVM.regs.nth(6))).orElse(0);
  const mixList = foldMixM(listMonad, list(finalVM.regs.nth(0), finalVM.regs.nth(2)), list(finalVM.regs.nth(5)), list(1, 3)).sum();

  const initConst: ConstState = {
    regs: vec(some(3), some(17), none<Int>(), some(89), none<Int>(), some(257), none<Int>(), some(1031)),
    knownHits: 0,
    foldedSum: 0,
  };
  const finalConst = withVec(program, (code) => runConstEpochs(code, count, 4, initConst));

  const initAbs: AbsState = {
    regs: vec(list(3, 7), list(17), list(41, 45), list(89), list(131), list(257, 260), list(521), list(1031)),
    branchTotal: 0,
    spreadSum: 0,
  };
  const finalAbs = withVec(program, (code) => runAbsEpochs(code, count, 4, initAbs));

  const regList = join(finalVM.regs.toList().map((x) => x.show()), ",");
  return `vm instrs=${count.show()} steps=${finalVM.steps.show()} pc=${finalVM.pc.show()} skips=${finalVM.skips.show()} acc=${finalVM.acc.show()} sum=${sumRegs(finalVM.regs).show()} digest=${codeDigest.show()} regs=[${regList}]\n`
    + `const hits=${finalConst.knownHits.show()} folded=${finalConst.foldedSum.show()}\n`
    + `abs branches=${finalAbs.branchTotal.show()} spread=${finalAbs.spreadSum.show()}\n`
    + `hkt mixState=${mixState.show()} mixOpt=${mixOpt.show()} mixList=${mixList.show()}`;
};

export const main: Main = runAll();
