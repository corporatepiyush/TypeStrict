// DeltaBlue: incremental constraint hierarchy solver (Octane / JetStream 3.0).
// Faithful port of Strength hierarchy, Variables, Stay/Edit/Equality/Scale constraints,
// Planner (incrementalAdd, incrementalRemove, addPropagate, removePropagateFrom,
// makePlan, extractPlanFromConstraints), chainTest, and projectionTest.
// Mutable object graph references are represented via flat arena indices.

const REQUIRED: Int = 0;
const STRONG_PREFERRED: Int = 1;
const PREFERRED: Int = 2;
const STRONG_DEFAULT: Int = 3;
const NORMAL: Int = 4;
const WEAK_DEFAULT: Int = 5;
const WEAKEST: Int = 6;

const DIR_NONE: Int = 0;
const DIR_FORWARD: Int = 1;
const DIR_BACKWARD: Int = -1;

const stronger = (s1: Int, s2: Int): boolean => s1 < s2;
const weaker = (s1: Int, s2: Int): boolean => s1 > s2;
const weakestOf = (s1: Int, s2: Int): Int => weaker(s1, s2) ? s1 : s2;

const nextWeaker = (s: Int): Int =>
  s === REQUIRED ? WEAKEST
  : s === STRONG_PREFERRED ? WEAK_DEFAULT
  : s === PREFERRED ? NORMAL
  : s === STRONG_DEFAULT ? STRONG_DEFAULT
  : s === NORMAL ? PREFERRED
  : REQUIRED;

type Variable = {
  name: string;
  value: Int;
  constraints: List<Int>;
  determinedBy: Option<Int>;
  mark: Int;
  walkStrength: Int;
  stay: boolean;
};

type ConstraintKind =
  | { tag: "stay"; output: Int; satisfied: boolean }
  | { tag: "edit"; output: Int; satisfied: boolean }
  | { tag: "equality"; v1: Int; v2: Int; direction: Int }
  | { tag: "scale"; v1: Int; v2: Int; scale: Int; offset: Int; direction: Int };

type Constraint = {
  strength: Int;
  kind: ConstraintKind;
};

type World = {
  vars: List<Variable>;
  cons: List<Constraint>;
  currentMark: Int;
  errors: Int;
};

const emptyWorld = (): World => ({
  vars: list<Variable>(),
  cons: list<Constraint>(),
  currentMark: 0,
  errors: 0,
});

const newVar = (w: World, name: string, initialValue: Int): { world: World; id: Int } => {
  const id = w.vars.len();
  const v: Variable = {
    name: name,
    value: initialValue,
    constraints: list<Int>(),
    determinedBy: none(),
    mark: 0,
    walkStrength: WEAKEST,
    stay: true,
  };
  return {
    world: { vars: w.vars.append(v), cons: w.cons, currentMark: w.currentMark, errors: w.errors },
    id: id,
  };
};

const updateVar = (w: World, vid: Int, f: (v: Variable) => Variable): World => ({
  vars: w.vars.update(vid, f),
  cons: w.cons,
  currentMark: w.currentMark,
  errors: w.errors,
});

const updateCon = (w: World, cid: Int, f: (c: Constraint) => Constraint): World => ({
  vars: w.vars,
  cons: w.cons.update(cid, f),
  currentMark: w.currentMark,
  errors: w.errors,
});

const varAddConstraint = (w: World, vid: Int, cid: Int): World =>
  updateVar(w, vid, (v) => ({
    name: v.name,
    value: v.value,
    constraints: v.constraints.append(cid),
    determinedBy: v.determinedBy,
    mark: v.mark,
    walkStrength: v.walkStrength,
    stay: v.stay,
  }));

const varRemoveConstraint = (w: World, vid: Int, cid: Int): World =>
  updateVar(w, vid, (v) => ({
    name: v.name,
    value: v.value,
    constraints: v.constraints.filter((x) => x !== cid),
    determinedBy: match(v.determinedBy, {
      none: () => none<Int>(),
      some: (d) => d.value === cid ? none<Int>() : some(d.value),
    }),
    mark: v.mark,
    walkStrength: v.walkStrength,
    stay: v.stay,
  }));

const setVarMark = (w: World, vid: Int, mark: Int): World =>
  updateVar(w, vid, (v) => ({
    name: v.name,
    value: v.value,
    constraints: v.constraints,
    determinedBy: v.determinedBy,
    mark: mark,
    walkStrength: v.walkStrength,
    stay: v.stay,
  }));

const setVarValue = (w: World, vid: Int, value: Int): World =>
  updateVar(w, vid, (v) => ({
    name: v.name,
    value: value,
    constraints: v.constraints,
    determinedBy: v.determinedBy,
    mark: v.mark,
    walkStrength: v.walkStrength,
    stay: v.stay,
  }));

const isSatisfied = (c: Constraint): boolean => match(c.kind, {
  stay: (k) => k.satisfied,
  edit: (k) => k.satisfied,
  equality: (k) => k.direction !== DIR_NONE,
  scale: (k) => k.direction !== DIR_NONE,
});

const isInput = (c: Constraint): boolean => match(c.kind, {
  edit: () => true,
  _: () => false,
});

const constraintOutput = (c: Constraint): Int => match(c.kind, {
  stay: (k) => k.output,
  edit: (k) => k.output,
  equality: (k) => k.direction === DIR_FORWARD ? k.v2 : k.v1,
  scale: (k) => k.direction === DIR_FORWARD ? k.v2 : k.v1,
});

const constraintInput = (c: Constraint): Int => match(c.kind, {
  stay: (k) => k.output,
  edit: (k) => k.output,
  equality: (k) => k.direction === DIR_FORWARD ? k.v1 : k.v2,
  scale: (k) => k.direction === DIR_FORWARD ? k.v1 : k.v2,
});

const markUnsatisfied = (w: World, cid: Int): World =>
  updateCon(w, cid, (c) => ({
    strength: c.strength,
    kind: match(c.kind, {
      stay: (k): ConstraintKind => ({ tag: "stay", output: k.output, satisfied: false }),
      edit: (k): ConstraintKind => ({ tag: "edit", output: k.output, satisfied: false }),
      equality: (k): ConstraintKind => ({ tag: "equality", v1: k.v1, v2: k.v2, direction: DIR_NONE }),
      scale: (k): ConstraintKind => ({ tag: "scale", v1: k.v1, v2: k.v2, scale: k.scale, offset: k.offset, direction: DIR_NONE }),
    }),
  }));

const addToGraph = (w: World, cid: Int): World => {
  const c = w.cons.at(cid);
  const w1 = match(c.kind, {
    stay: (k) => varAddConstraint(w, k.output, cid),
    edit: (k) => varAddConstraint(w, k.output, cid),
    equality: (k) => varAddConstraint(varAddConstraint(w, k.v1, cid), k.v2, cid),
    scale: (k) => varAddConstraint(varAddConstraint(varAddConstraint(varAddConstraint(w, k.v1, cid), k.v2, cid), k.scale, cid), k.offset, cid),
  });
  return markUnsatisfied(w1, cid);
};

const removeFromGraph = (w: World, cid: Int): World => {
  const c = w.cons.at(cid);
  const w1 = match(c.kind, {
    stay: (k) => varRemoveConstraint(w, k.output, cid),
    edit: (k) => varRemoveConstraint(w, k.output, cid),
    equality: (k) => varRemoveConstraint(varRemoveConstraint(w, k.v1, cid), k.v2, cid),
    scale: (k) => varRemoveConstraint(varRemoveConstraint(varRemoveConstraint(varRemoveConstraint(w, k.v1, cid), k.v2, cid), k.scale, cid), k.offset, cid),
  });
  return markUnsatisfied(w1, cid);
};

// Matches Octane/deltablue.js BinaryConstraint.prototype.chooseMethod
const binaryChooseDirection = (w: World, strength: Int, v1id: Int, v2id: Int, mark: Int): Int => {
  const v1 = w.vars.at(v1id);
  const v2 = w.vars.at(v2id);
  return v1.mark === mark
    ? (v2.mark !== mark && stronger(strength, v2.walkStrength) ? DIR_FORWARD : DIR_NONE)
    : v2.mark === mark
      ? (v1.mark !== mark && stronger(strength, v1.walkStrength) ? DIR_BACKWARD : DIR_NONE)
      : weaker(v1.walkStrength, v2.walkStrength)
        ? (stronger(strength, v1.walkStrength) ? DIR_BACKWARD : DIR_NONE)
        : (stronger(strength, v2.walkStrength) ? DIR_FORWARD : DIR_BACKWARD);
};

const chooseMethod = (w: World, cid: Int, mark: Int): World => {
  const c = w.cons.at(cid);
  return updateCon(w, cid, (con) => ({
    strength: con.strength,
    kind: match(con.kind, {
      stay: (k): ConstraintKind => {
        const out = w.vars.at(k.output);
        return { tag: "stay", output: k.output, satisfied: out.mark !== mark && stronger(con.strength, out.walkStrength) };
      },
      edit: (k): ConstraintKind => {
        const out = w.vars.at(k.output);
        return { tag: "edit", output: k.output, satisfied: out.mark !== mark && stronger(con.strength, out.walkStrength) };
      },
      equality: (k): ConstraintKind => ({
        tag: "equality",
        v1: k.v1,
        v2: k.v2,
        direction: binaryChooseDirection(w, c.strength, k.v1, k.v2, mark),
      }),
      scale: (k): ConstraintKind => ({
        tag: "scale",
        v1: k.v1,
        v2: k.v2,
        scale: k.scale,
        offset: k.offset,
        direction: binaryChooseDirection(w, c.strength, k.v1, k.v2, mark),
      }),
    }),
  }));
};

const markInputs = (w: World, cid: Int, mark: Int): World => {
  const c = w.cons.at(cid);
  return match(c.kind, {
    stay: () => w,
    edit: () => w,
    equality: () => setVarMark(w, constraintInput(c), mark),
    scale: (k) => setVarMark(setVarMark(setVarMark(w, constraintInput(c), mark), k.scale, mark), k.offset, mark),
  });
};

const executeConstraint = (w: World, cid: Int): World => {
  const c = w.cons.at(cid);
  return match(c.kind, {
    stay: () => w,
    edit: () => w,
    equality: () => setVarValue(w, constraintOutput(c), w.vars.at(constraintInput(c)).value),
    scale: (k) => {
      const sv = w.vars.at(k.scale).value;
      const ov = w.vars.at(k.offset).value;
      return k.direction === DIR_FORWARD
        ? setVarValue(w, k.v2, w.vars.at(k.v1).value * sv + ov)
        : match(sv.nonZero(), {
            none: () => ({ vars: w.vars, cons: w.cons, currentMark: w.currentMark, errors: w.errors + 1 }),
            some: (nz) => setVarValue(w, k.v1, (w.vars.at(k.v2).value - ov) / nz.value),
          });
    },
  });
};

const recalculate = (w: World, cid: Int): World => {
  const c = w.cons.at(cid);
  return match(c.kind, {
    stay: (k) => {
      const w1 = updateVar(w, k.output, (v) => ({
        name: v.name, value: v.value, constraints: v.constraints, determinedBy: v.determinedBy,
        mark: v.mark, walkStrength: c.strength, stay: true,
      }));
      return executeConstraint(w1, cid);
    },
    edit: (k) => updateVar(w, k.output, (v) => ({
      name: v.name, value: v.value, constraints: v.constraints, determinedBy: v.determinedBy,
      mark: v.mark, walkStrength: c.strength, stay: false,
    })),
    equality: () => {
      const ihn = w.vars.at(constraintInput(c));
      const outId = constraintOutput(c);
      const ws = weakestOf(c.strength, ihn.walkStrength);
      const stay = ihn.stay;
      const w1 = updateVar(w, outId, (v) => ({
        name: v.name, value: v.value, constraints: v.constraints, determinedBy: v.determinedBy,
        mark: v.mark, walkStrength: ws, stay: stay,
      }));
      return stay ? executeConstraint(w1, cid) : w1;
    },
    scale: (k) => {
      const ihn = w.vars.at(constraintInput(c));
      const outId = constraintOutput(c);
      const ws = weakestOf(c.strength, ihn.walkStrength);
      const stay = ihn.stay && w.vars.at(k.scale).stay && w.vars.at(k.offset).stay;
      const w1 = updateVar(w, outId, (v) => ({
        name: v.name, value: v.value, constraints: v.constraints, determinedBy: v.determinedBy,
        mark: v.mark, walkStrength: ws, stay: stay,
      }));
      return stay ? executeConstraint(w1, cid) : w1;
    },
  });
};

const inputsKnown = (w: World, cid: Int, mark: Int): boolean => {
  const c = w.cons.at(cid);
  return match(c.kind, {
    stay: () => true,
    edit: () => true,
    _: () => {
      const inp = w.vars.at(constraintInput(c));
      return inp.mark === mark || inp.stay || match(inp.determinedBy, { none: () => true, some: () => false });
    },
  });
};

const addConstraintsConsumingTo = (w: World, vid: Int, coll: List<Int>): List<Int> => {
  const v = w.vars.at(vid);
  const det = match(v.determinedBy, { none: () => -1, some: (d) => d.value });
  return v.constraints.fold(coll, (acc, cid) =>
    cid !== det && isSatisfied(w.cons.at(cid)) ? acc.append(cid) : acc,
  );
};

const newMark = (w: World): { world: World; mark: Int } => {
  const m = w.currentMark + 1;
  return {
    world: { vars: w.vars, cons: w.cons, currentMark: m, errors: w.errors },
    mark: m,
  };
};

const collectUnsatisfied = (w: World, cs: List<Int>, i: Int, out: List<Int>): List<Int> =>
  i >= cs.len() ? out
  : collectUnsatisfied(w, cs, i + 1, !isSatisfied(w.cons.at(cs.at(i))) ? out.append(cs.at(i)) : out);

const propagateDownstream = (
  w: World,
  cs: List<Int>,
  i: Int,
  det: Int,
  todo: List<Int>,
): { world: World; todo: List<Int> } =>
  i >= cs.len()
    ? { world: w, todo: todo }
    : propagateDownstreamStep(w, cs, i, det, todo, cs.at(i));

const propagateDownstreamStep = (
  w: World,
  cs: List<Int>,
  i: Int,
  det: Int,
  todo: List<Int>,
  nextCid: Int,
): { world: World; todo: List<Int> } => {
  const c = w.cons.at(nextCid);
  return nextCid !== det && isSatisfied(c)
    ? propagateDownstream(recalculate(w, nextCid), cs, i + 1, det, todo.append(constraintOutput(c)))
    : propagateDownstream(w, cs, i + 1, det, todo);
};

const removePropagateLoop = (
  w: World,
  todo: List<Int>,
  unsatisfied: List<Int>,
): { world: World; unsatisfied: List<Int> } => {
  const n = todo.len();
  return n <= 0
    ? { world: w, unsatisfied: unsatisfied }
    : removePropagatePop(w, todo.at(n - 1), todo.dropLast(), unsatisfied);
};

const removePropagatePop = (
  w: World,
  vid: Int,
  restTodo: List<Int>,
  unsatisfied: List<Int>,
): { world: World; unsatisfied: List<Int> } => {
  const v = w.vars.at(vid);
  const unsat1 = collectUnsatisfied(w, v.constraints, 0, unsatisfied);
  const det = match(v.determinedBy, { none: () => -1, some: (d) => d.value });
  const step = propagateDownstream(w, v.constraints, 0, det, restTodo);
  return removePropagateLoop(step.world, step.todo, unsat1);
};

const removePropagateFrom = (w: World, outId: Int): { world: World; unsatisfied: List<Int> } => {
  const w1 = updateVar(w, outId, (v) => ({
    name: v.name,
    value: v.value,
    constraints: v.constraints,
    determinedBy: none(),
    mark: v.mark,
    walkStrength: WEAKEST,
    stay: true,
  }));
  return removePropagateLoop(w1, list(outId), list<Int>());
};

const addPropagateLoop = (w: World, rootCid: Int, mark: Int, todo: List<Int>): { world: World; ok: boolean } => {
  const n = todo.len();
  return n <= 0
    ? { world: w, ok: true }
    : addPropagatePop(w, rootCid, mark, todo.at(n - 1), todo.dropLast());
};

const addPropagatePop = (w: World, rootCid: Int, mark: Int, dCid: Int, restTodo: List<Int>): { world: World; ok: boolean } => {
  const outId = constraintOutput(w.cons.at(dCid));
  return w.vars.at(outId).mark === mark
    ? { world: incrementalRemove(w, rootCid), ok: false }
    : addPropagateContinue(recalculate(w, dCid), rootCid, mark, outId, restTodo);
};

const addPropagateContinue = (w: World, rootCid: Int, mark: Int, outId: Int, restTodo: List<Int>): { world: World; ok: boolean } =>
  addPropagateLoop(w, rootCid, mark, addConstraintsConsumingTo(w, outId, restTodo));

const addPropagate = (w: World, cid: Int, mark: Int): { world: World; ok: boolean } =>
  addPropagateLoop(w, cid, mark, list(cid));

const satisfy = (w: World, cid: Int, mark: Int): { world: World; overridden: Option<Int> } => {
  const w1 = chooseMethod(w, cid, mark);
  const c = w1.cons.at(cid);
  return !isSatisfied(c)
    ? {
        world: c.strength === REQUIRED
          ? { vars: w1.vars, cons: w1.cons, currentMark: w1.currentMark, errors: w1.errors + 1 }
          : w1,
        overridden: none(),
      }
    : satisfyApply(w1, cid, mark);
};

const satisfyApply = (w: World, cid: Int, mark: Int): { world: World; overridden: Option<Int> } => {
  const w1 = markInputs(w, cid, mark);
  const outId = constraintOutput(w1.cons.at(cid));
  const overridden = w1.vars.at(outId).determinedBy;
  const w2 = match(overridden, {
    none: () => w1,
    some: (ov) => markUnsatisfied(w1, ov.value),
  });
  const w3 = updateVar(w2, outId, (v) => ({
    name: v.name,
    value: v.value,
    constraints: v.constraints,
    determinedBy: some(cid),
    mark: v.mark,
    walkStrength: v.walkStrength,
    stay: v.stay,
  }));
  const prop = addPropagate(w3, cid, mark);
  const w4 = prop.ok
    ? prop.world
    : { vars: prop.world.vars, cons: prop.world.cons, currentMark: prop.world.currentMark, errors: prop.world.errors + 1 };
  const w5 = setVarMark(w4, outId, mark);
  return { world: w5, overridden: overridden };
};

const incrementalAddLoop = (w: World, cid: Int, mark: Int): World => {
  const res = satisfy(w, cid, mark);
  return match(res.overridden, {
    none: () => res.world,
    some: (ov) => incrementalAddLoop(res.world, ov.value, mark),
  });
};

const incrementalAdd = (w: World, cid: Int): World => {
  const nm = newMark(w);
  return incrementalAddLoop(nm.world, cid, nm.mark);
};

const readdAtStrength = (w: World, unsat: List<Int>, i: Int, strength: Int): World =>
  i >= unsat.len()
    ? w
    : readdAtStrength(
        w.cons.at(unsat.at(i)).strength === strength ? incrementalAdd(w, unsat.at(i)) : w,
        unsat,
        i + 1,
        strength,
      );

const incrementalRemoveStrengthLoop = (w: World, unsat: List<Int>, strength: Int): World => {
  const w1 = readdAtStrength(w, unsat, 0, strength);
  const next = nextWeaker(strength);
  return next !== WEAKEST ? incrementalRemoveStrengthLoop(w1, unsat, next) : w1;
};

const incrementalRemove = (w: World, cid: Int): World => {
  const outId = constraintOutput(w.cons.at(cid));
  const w1 = removeFromGraph(markUnsatisfied(w, cid), cid);
  const prop = removePropagateFrom(w1, outId);
  return incrementalRemoveStrengthLoop(prop.world, prop.unsatisfied, REQUIRED);
};

const addConstraint = (w: World, c: Constraint): { world: World; id: Int } => {
  const cid = w.cons.len();
  const w1: World = { vars: w.vars, cons: w.cons.append(c), currentMark: w.currentMark, errors: w.errors };
  const w2 = incrementalAdd(addToGraph(w1, cid), cid);
  return { world: w2, id: cid };
};

const destroyConstraint = (w: World, cid: Int): World =>
  isSatisfied(w.cons.at(cid)) ? incrementalRemove(w, cid) : removeFromGraph(w, cid);

const makePlanLoop = (w: World, mark: Int, todo: List<Int>, plan: List<Int>): { world: World; plan: List<Int> } => {
  const n = todo.len();
  return n <= 0
    ? { world: w, plan: plan }
    : makePlanPop(w, mark, todo.at(n - 1), todo.dropLast(), plan);
};

const makePlanPop = (w: World, mark: Int, cid: Int, restTodo: List<Int>, plan: List<Int>): { world: World; plan: List<Int> } => {
  const outId = constraintOutput(w.cons.at(cid));
  return w.vars.at(outId).mark !== mark && inputsKnown(w, cid, mark)
    ? makePlanAccept(setVarMark(w, outId, mark), mark, cid, outId, restTodo, plan.append(cid))
    : makePlanLoop(w, mark, restTodo, plan);
};

const makePlanAccept = (w: World, mark: Int, _cid: Int, outId: Int, restTodo: List<Int>, plan: List<Int>): { world: World; plan: List<Int> } =>
  makePlanLoop(w, mark, addConstraintsConsumingTo(w, outId, restTodo), plan);

const makePlan = (w: World, sources: List<Int>): { world: World; plan: List<Int> } => {
  const nm = newMark(w);
  return makePlanLoop(nm.world, nm.mark, sources, list<Int>());
};

const extractPlanFromConstraints = (w: World, constraints: List<Int>): { world: World; plan: List<Int> } => {
  const sources = constraints.filter((cid) => {
    const c = w.cons.at(cid);
    return isInput(c) && isSatisfied(c);
  });
  return makePlan(w, sources);
};

const executePlanLoop = (w: World, plan: List<Int>, i: Int): World =>
  i >= plan.len() ? w : executePlanLoop(executeConstraint(w, plan.at(i)), plan, i + 1);

const executePlan = (w: World, plan: List<Int>): World => executePlanLoop(w, plan, 0);

// ---- Benchmarks: chainTest & projectionTest ----

const buildChain = (
  w: World,
  i: Int,
  n: Int,
  prev: Option<Int>,
  first: Int,
  last: Int,
): { world: World; first: Int; last: Int } =>
  i > n
    ? { world: w, first: first, last: last }
    : buildChainStep(w, i, n, prev, first, last);

const buildChainStep = (
  w: World,
  i: Int,
  n: Int,
  prev: Option<Int>,
  first: Int,
  last: Int,
): { world: World; first: Int; last: Int } => {
  const created = newVar(w, `v${i.show()}`, 0);
  const vid = created.id;
  const w1 = match(prev, {
    none: () => created.world,
    some: (p) => addConstraint(created.world, {
      strength: REQUIRED,
      kind: { tag: "equality", v1: p.value, v2: vid, direction: DIR_NONE },
    }).world,
  });
  const nextFirst = i === 0 ? vid : first;
  const nextLast = i === n ? vid : last;
  return buildChain(w1, i + 1, n, some(vid), nextFirst, nextLast);
};

const runChainPlan = (w: World, first: Int, last: Int, plan: List<Int>, i: Int, checksum: Int): { world: World; checksum: Int } => {
  return i >= 100
    ? { world: w, checksum: checksum }
    : runChainPlanStep(executePlan(setVarValue(w, first, i), plan), first, last, plan, i, checksum);
};

const runChainPlanStep = (w: World, first: Int, last: Int, plan: List<Int>, i: Int, checksum: Int): { world: World; checksum: Int } => {
  const got = w.vars.at(last).value;
  const w1 = got !== i
    ? { vars: w.vars, cons: w.cons, currentMark: w.currentMark, errors: w.errors + 1 }
    : w;
  return runChainPlan(w1, first, last, plan, i + 1, checksum + got);
};

const chainTest = (n: Int): { checksum: Int; marks: Int; planLen: Int; errors: Int } => {
  const built = buildChain(emptyWorld(), 0, n, none(), 0, 0);
  const w1 = addConstraint(built.world, {
    strength: STRONG_DEFAULT,
    kind: { tag: "stay", output: built.last, satisfied: false },
  }).world;
  const editAdded = addConstraint(w1, {
    strength: PREFERRED,
    kind: { tag: "edit", output: built.first, satisfied: false },
  });
  const planned = extractPlanFromConstraints(editAdded.world, list(editAdded.id));
  const done = runChainPlan(planned.world, built.first, built.last, planned.plan, 0, 0);
  return {
    checksum: done.checksum,
    marks: done.world.currentMark,
    planLen: planned.plan.len(),
    errors: done.world.errors,
  };
};

const changeLoop = (w: World, vid: Int, newValue: Int, plan: List<Int>, i: Int): World =>
  i >= 10 ? w : changeLoop(executePlan(setVarValue(w, vid, newValue), plan), vid, newValue, plan, i + 1);

const change = (w: World, vid: Int, newValue: Int): { world: World; planLen: Int } => {
  const editAdded = addConstraint(w, {
    strength: PREFERRED,
    kind: { tag: "edit", output: vid, satisfied: false },
  });
  const planned = extractPlanFromConstraints(editAdded.world, list(editAdded.id));
  const w1 = changeLoop(planned.world, vid, newValue, planned.plan, 0);
  const w2 = destroyConstraint(w1, editAdded.id);
  return { world: w2, planLen: planned.plan.len() };
};

const buildProjection = (
  w: World,
  i: Int,
  n: Int,
  scaleId: Int,
  offsetId: Int,
  dests: List<Int>,
  lastSrc: Int,
  lastDst: Int,
): { world: World; dests: List<Int>; lastSrc: Int; lastDst: Int } =>
  i >= n
    ? { world: w, dests: dests, lastSrc: lastSrc, lastDst: lastDst }
    : buildProjectionStep(w, i, n, scaleId, offsetId, dests);

const buildProjectionStep = (
  w: World,
  i: Int,
  n: Int,
  scaleId: Int,
  offsetId: Int,
  dests: List<Int>,
): { world: World; dests: List<Int>; lastSrc: Int; lastDst: Int } => {
  const s = newVar(w, `src${i.show()}`, i);
  const d = newVar(s.world, `dst${i.show()}`, i);
  const w1 = addConstraint(d.world, {
    strength: NORMAL,
    kind: { tag: "stay", output: s.id, satisfied: false },
  }).world;
  const w2 = addConstraint(w1, {
    strength: REQUIRED,
    kind: { tag: "scale", v1: s.id, v2: d.id, scale: scaleId, offset: offsetId, direction: DIR_NONE },
  }).world;
  return buildProjection(w2, i + 1, n, scaleId, offsetId, dests.append(d.id), s.id, d.id);
};

const checkDests = (w: World, dests: List<Int>, i: Int, limit: Int, mult: Int, addend: Int, sum: Int, errs: Int): { sum: Int; errs: Int } =>
  i >= limit
    ? { sum: sum, errs: errs }
    : checkDestsStep(w, dests, i, limit, mult, addend, sum, errs, w.vars.at(dests.at(i)).value);

const checkDestsStep = (w: World, dests: List<Int>, i: Int, limit: Int, mult: Int, addend: Int, sum: Int, errs: Int, got: Int): { sum: Int; errs: Int } =>
  checkDests(w, dests, i + 1, limit, mult, addend, sum + got, got !== i * mult + addend ? errs + 1 : errs);

const projectionTest = (n: Int): { checksum: Int; marks: Int; planLens: Int; errors: Int } => {
  const s0 = newVar(emptyWorld(), "scale", 10);
  const o0 = newVar(s0.world, "offset", 1000);
  const built = buildProjection(o0.world, 0, n, s0.id, o0.id, list<Int>(), 0, 0);

  const c1 = change(built.world, built.lastSrc, 17);
  const v1 = c1.world.vars.at(built.lastDst).value;
  const e1 = v1 !== 1170 ? 1 : 0;

  const c2 = change(c1.world, built.lastDst, 1050);
  const v2 = c2.world.vars.at(built.lastSrc).value;
  const e2 = v2 !== 5 ? 1 : 0;

  const c3 = change(c2.world, s0.id, 5);
  const chk3 = checkDests(c3.world, built.dests, 0, n - 1, 5, 1000, 0, 0);

  const c4 = change(c3.world, o0.id, 2000);
  const chk4 = checkDests(c4.world, built.dests, 0, n - 1, 5, 2000, 0, 0);

  const lastDstFinal = c4.world.vars.at(built.lastDst).value;
  return {
    checksum: v1 + v2 + chk3.sum + chk4.sum + lastDstFinal,
    marks: c4.world.currentMark,
    planLens: c1.planLen + c2.planLen + c3.planLen + c4.planLen,
    errors: c4.world.errors + e1 + e2 + chk3.errs + chk4.errs,
  };
};

const runAll = (iter: Int, chainSum: Int, projSum: Int, markSum: Int, planSum: Int, errSum: Int): string => {
  return iter <= 0
    ? `${chainSum.show()} ${projSum.show()} ${markSum.show()} ${planSum.show()} ${errSum.show()}`
    : runAllStep(iter, chainSum, projSum, markSum, planSum, errSum, chainTest(100), projectionTest(100));
};

const runAllStep = (
  iter: Int,
  chainSum: Int,
  projSum: Int,
  markSum: Int,
  planSum: Int,
  errSum: Int,
  c: { checksum: Int; marks: Int; planLen: Int; errors: Int },
  p: { checksum: Int; marks: Int; planLens: Int; errors: Int },
): string =>
  runAll(
    iter - 1,
    chainSum + c.checksum,
    projSum + p.checksum,
    markSum + c.marks + p.marks,
    planSum + c.planLen + p.planLens,
    errSum + c.errors + p.errors,
  );

export const main: Main = runAll(20, 0, 0, 0, 0, 0);
