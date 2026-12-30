// Richards: an operating system's task scheduler (Martin Richards), as in Octane and
// JetStream. Six tasks pass packets around; the counts of queued and held tasks check it.
type Packet = { id: Int; kind: Int; a1: Int; a2: List<Int> };
type Data =
  | { tag: "idle"; v1: Int; count: Int }
  | { tag: "worker"; destination: Int; counter: Int }
  | { tag: "handler"; work: List<Packet>; devices: List<Packet> }
  | { tag: "device"; pending: List<Packet> };
type Task = { present: boolean; priority: Int; queue: List<Packet>; pending: boolean; waiting: boolean; held: boolean; data: Data };
type World = { tasks: List<Task>; current: Int; queued: Int; holds: Int };

const absent: Task = { present: false, priority: 0, queue: list<Packet>(), pending: false, waiting: false, held: false, data: { tag: "device", pending: list<Packet>() } };
// task identities, and the order in which the list of tasks is walked: by falling priority
const idle = 0;
const workerId = 1;
const handlerA = 2;
const handlerB = 3;
const deviceA = 4;
const deviceB = 5;
const after = (id: Int): Int => id - 1;
const work = 1;
const forDevice = 0;
const dataSize = 4;

const packet = (id: Int, kind: Int): Packet => ({ id: id, kind: kind, a1: 0, a2: list(0, 0, 0, 0) });

const heldOrSuspended = (t: Task): boolean => t.held || (!t.pending && t.waiting);
const change = (w: World, id: Int, f: (t: Task) => Task): World => ({ tasks: w.tasks.update(id, f), current: w.current, queued: w.queued, holds: w.holds });
const move = (w: World, to: Int): World => ({ tasks: w.tasks, current: to, queued: w.queued, holds: w.holds });

// put a packet on a task's queue; a task of higher priority than the running one takes over
const post = (w: World, p: Packet, running: Int): World => {
  const id = p.id;
  const target = w.tasks.at(id);
  const sent: Packet = { id: w.current, kind: p.kind, a1: p.a1, a2: p.a2 };
  const counted: World = { tasks: w.tasks, current: w.current, queued: w.queued + 1, holds: w.holds };
  const overtakes = w.tasks.at(running).priority < target.priority;
  return !target.present ? move(w, -1)
    : target.queue.len() === 0
      ? { tasks: counted.tasks.set(id, { present: true, priority: target.priority, queue: list(sent), pending: true, waiting: target.waiting, held: target.held, data: target.data }),
          current: overtakes ? id : running, queued: counted.queued, holds: counted.holds }
      : { tasks: counted.tasks.set(id, { present: true, priority: target.priority, queue: target.queue.append(sent), pending: target.pending, waiting: target.waiting, held: target.held, data: target.data }),
          current: running, queued: counted.queued, holds: counted.holds };
};

const hold = (w: World): World => {
  const id = w.current;
  const t = w.tasks.at(id);
  return {
    tasks: w.tasks.set(id, { present: true, priority: t.priority, queue: t.queue, pending: t.pending, waiting: t.waiting, held: true, data: t.data }),
    current: after(id), queued: w.queued, holds: w.holds + 1,
  };
};
const release = (w: World, id: Int): World => {
  const t = w.tasks.at(id);
  const overtakes = w.tasks.at(w.current).priority < t.priority;
  const current = w.current;
  const freed = change(w, id, (x) => ({ present: x.present, priority: x.priority, queue: x.queue, pending: x.pending, waiting: x.waiting, held: false, data: x.data }));
  return move(freed, overtakes ? id : current);
};
const suspend = (w: World): World =>
  change(w, w.current, (x) => ({ present: x.present, priority: x.priority, queue: x.queue, pending: x.pending, waiting: true, held: x.held, data: x.data }));

const withData = (t: Task, data: Data): Task => ({ present: t.present, priority: t.priority, queue: t.queue, pending: t.pending, waiting: t.waiting, held: t.held, data: data });
const store = (w: World, data: Data): World => change(w, w.current, (t) => withData(t, data));

// workers make up data: the packet's four words
const fill = (a2: List<Int>, counter: Int, i: Int): { words: List<Int>; counter: Int } => {
  const next = counter + 1;
  const kept = next > 26 ? 1 : next;
  return i < dataSize ? fill(a2.append(kept), kept, i + 1) : { words: a2, counter: counter };
};

const run = (w: World, p: Option<Packet>): World => {
  const id = w.current;
  const t = w.tasks.at(id);
  return match(t.data, {
    idle: (d) => {
      const left = d.count - 1;
      return left === 0 ? hold(store(w, { tag: "idle", v1: d.v1, count: left }))
        : d.v1.and(1) === 0
          ? release(store(w, { tag: "idle", v1: d.v1.shiftRight(1), count: left }), deviceA)
          : release(store(w, { tag: "idle", v1: d.v1.shiftRight(1).xor(0xd008), count: left }), deviceB);
    },
    worker: (d) => match(p, {
      none: () => suspend(w),
      some: (got) => {
        const to = d.destination === handlerA ? handlerB : handlerA;
        const made = fill(list<Int>(), d.counter, 0);
        return post(store(w, { tag: "worker", destination: to, counter: made.counter }), { id: to, kind: got.value.kind, a1: 0, a2: made.words }, id);
      },
    }),
    handler: (d) => {
      const jobs = match(p, { none: () => d.work, some: (got) => got.value.kind === work ? d.work.append(got.value) : d.work });
      const parts = match(p, { none: () => d.devices, some: (got) => got.value.kind === work ? d.devices : d.devices.append(got.value) });
      return match(jobs.get(0), {
        none: () => suspend(store(w, { tag: "handler", work: jobs, devices: parts })),
        some: (job) => {
          const count = job.value.a1;
          return count < dataSize
            ? match(parts.get(0), {
                none: () => suspend(store(w, { tag: "handler", work: jobs, devices: parts })),
                some: (part) => {
                  const updated: Packet = { id: job.value.id, kind: job.value.kind, a1: count + 1, a2: job.value.a2 };
                  const sending: Packet = { id: part.value.id, kind: part.value.kind, a1: job.value.a2.get(count).orElse(0), a2: part.value.a2 };
                  return post(store(w, { tag: "handler", work: list(updated).concat(jobs.drop(1)), devices: parts.drop(1) }), sending, id);
                },
              })
            : post(store(w, { tag: "handler", work: jobs.drop(1), devices: parts }), job.value, id);
        },
      });
    },
    device: (d) => match(p, {
      some: (got) => hold(store(w, { tag: "device", pending: list(got.value) })),
      none: () => match(d.pending.get(0), {
        none: () => suspend(w),
        some: (held) => post(store(w, { tag: "device", pending: list<Packet>() }), held.value, id),
      }),
    }),
  });
};

const schedule = (w: World): World => {
  const id = w.current;
  return id < 0 ? w : schedule(step(w, id, w.tasks.at(id)));
};
const step = (w: World, id: Int, t: Task): World =>
  !t.present || heldOrSuspended(t) ? move(w, after(id))
  : t.waiting && t.pending
    ? match(t.queue.get(0), {
        none: () => run(w, none()),
        some: (first) => {
          const rest = t.queue.drop(1);
          const taken: Task = { present: true, priority: t.priority, queue: rest, pending: rest.len() !== 0, waiting: false, held: t.held, data: t.data };
          return run(change(w, id, (_) => taken), some(first.value));
        },
      })
    : run(w, none());

const task = (priority: Int, queue: List<Packet>, pending: boolean, waiting: boolean, data: Data): Task =>
  ({ present: true, priority: priority, queue: queue, pending: pending, waiting: waiting, held: false, data: data });

const simulate = (count: Int): World => {
  const tasks = filled(6, absent)
    .set(idle, task(0, list<Packet>(), false, false, { tag: "idle", v1: 1, count: count }))
    .set(workerId, task(1000, list(packet(workerId, work), packet(workerId, work)), true, true, { tag: "worker", destination: handlerA, counter: 0 }))
    .set(handlerA, task(2000, list(packet(deviceA, forDevice), packet(deviceA, forDevice), packet(deviceA, forDevice)), true, true, { tag: "handler", work: list<Packet>(), devices: list<Packet>() }))
    .set(handlerB, task(3000, list(packet(deviceB, forDevice), packet(deviceB, forDevice), packet(deviceB, forDevice)), true, true, { tag: "handler", work: list<Packet>(), devices: list<Packet>() }))
    .set(deviceA, task(4000, list<Packet>(), false, true, { tag: "device", pending: list<Packet>() }))
    .set(deviceB, task(5000, list<Packet>(), false, true, { tag: "device", pending: list<Packet>() }));
  return schedule({ tasks: tasks, current: deviceB, queued: 0, holds: 0 });
};

const repeat = (n: Int, out: string): string => {
  const w = simulate(10000);
  return n <= 1 ? `${w.queued.show()} ${w.holds.show()}` : repeat(n - 1, out);
};
export const main: Main = repeat(20, "");
