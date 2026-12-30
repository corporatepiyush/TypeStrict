// Real-time 3D Aircraft Collision Detector (JetStream 3 / CDjs) — Node.js twin.
"use strict";

const MIN_X = 0.0;
const MIN_Y = 0.0;
const MAX_X = 1000.0;
const MAX_Y = 1000.0;
const MIN_Z = 0.0;
const MAX_Z = 10.0;
const PROXIMITY_RADIUS = 1.0;
const GOOD_VOXEL_SIZE = PROXIMITY_RADIUS * 2.0;

function compareNumbers(a, b) {
  if (a === b) return 0;
  if (a < b) return -1;
  if (a > b) return 1;
  return a === a ? 1 : -1;
}

class CallSign {
  constructor(value) { this._value = value; }
  compareTo(other) {
    if (this._value === other._value) return 0;
    return this._value < other._value ? -1 : 1;
  }
}

class Vector2D {
  constructor(x, y) { this.x = x; this.y = y; }
  plus(other) { return new Vector2D(this.x + other.x, this.y + other.y); }
  minus(other) { return new Vector2D(this.x - other.x, this.y - other.y); }
  compareTo(other) {
    const r = compareNumbers(this.x, other.x);
    return r !== 0 ? r : compareNumbers(this.y, other.y);
  }
}

class Vector3D {
  constructor(x, y, z) { this.x = x; this.y = y; this.z = z; }
  plus(other) { return new Vector3D(this.x + other.x, this.y + other.y, this.z + other.z); }
  minus(other) { return new Vector3D(this.x - other.x, this.y - other.y, this.z - other.z); }
  dot(other) { return this.x * other.x + this.y * other.y + this.z * other.z; }
  squaredMagnitude() { return this.dot(this); }
  magnitude() { return Math.sqrt(this.squaredMagnitude()); }
  times(k) { return new Vector3D(this.x * k, this.y * k, this.z * k); }
}

function treeMinimum(x) {
  while (x.left) x = x.left;
  return x;
}

class RBNode {
  constructor(key, value) {
    this.key = key;
    this.value = value;
    this.left = null;
    this.right = null;
    this.parent = null;
    this.color = "red";
  }
  successor() {
    let x = this;
    if (x.right) return treeMinimum(x.right);
    let y = x.parent;
    while (y && x === y.right) {
      x = y;
      y = y.parent;
    }
    return y;
  }
}

class RedBlackTree {
  constructor() { this._root = null; }
  put(key, value) {
    const ins = this._treeInsert(key, value);
    if (!ins.isNewEntry) return ins.oldValue;
    let x = ins.newNode;
    while (x !== this._root && x.parent.color === "red") {
      if (x.parent === x.parent.parent.left) {
        const y = x.parent.parent.right;
        if (y && y.color === "red") {
          x.parent.color = "black";
          y.color = "black";
          x.parent.parent.color = "red";
          x = x.parent.parent;
        } else {
          if (x === x.parent.right) {
            x = x.parent;
            this._leftRotate(x);
          }
          x.parent.color = "black";
          x.parent.parent.color = "red";
          this._rightRotate(x.parent.parent);
        }
      } else {
        const y = x.parent.parent.left;
        if (y && y.color === "red") {
          x.parent.color = "black";
          y.color = "black";
          x.parent.parent.color = "red";
          x = x.parent.parent;
        } else {
          if (x === x.parent.left) {
            x = x.parent;
            this._rightRotate(x);
          }
          x.parent.color = "black";
          x.parent.parent.color = "red";
          this._leftRotate(x.parent.parent);
        }
      }
    }
    this._root.color = "black";
    return null;
  }
  remove(key) {
    const z = this._findNode(key);
    if (!z) return null;
    const y = (!z.left || !z.right) ? z : z.successor();
    const x = y.left ? y.left : y.right;
    let xParent;
    if (x) {
      x.parent = y.parent;
      xParent = x.parent;
    } else {
      xParent = y.parent;
    }
    if (!y.parent) {
      this._root = x;
    } else if (y === y.parent.left) {
      y.parent.left = x;
    } else {
      y.parent.right = x;
    }
    if (y !== z) {
      if (y.color === "black") this._removeFixup(x, xParent);
      y.parent = z.parent;
      y.color = z.color;
      y.left = z.left;
      y.right = z.right;
      if (z.left) z.left.parent = y;
      if (z.right) z.right.parent = y;
      if (z.parent) {
        if (z.parent.left === z) z.parent.left = y;
        else z.parent.right = y;
      } else {
        this._root = y;
      }
    } else if (y.color === "black") {
      this._removeFixup(x, xParent);
    }
    return z.value;
  }
  get(key) {
    const node = this._findNode(key);
    return node ? node.value : null;
  }
  forEach(callback) {
    if (!this._root) return;
    for (let cur = treeMinimum(this._root); cur; cur = cur.successor()) {
      callback(cur.key, cur.value);
    }
  }
  _findNode(key) {
    for (let cur = this._root; cur;) {
      const cmp = key.compareTo(cur.key);
      if (cmp === 0) return cur;
      cur = cmp < 0 ? cur.left : cur.right;
    }
    return null;
  }
  _treeInsert(key, value) {
    let y = null;
    let x = this._root;
    while (x) {
      y = x;
      const cmp = key.compareTo(x.key);
      if (cmp < 0) x = x.left;
      else if (cmp > 0) x = x.right;
      else {
        const oldValue = x.value;
        x.value = value;
        return { isNewEntry: false, oldValue };
      }
    }
    const z = new RBNode(key, value);
    z.parent = y;
    if (!y) this._root = z;
    else if (key.compareTo(y.key) < 0) y.left = z;
    else y.right = z;
    return { isNewEntry: true, newNode: z };
  }
  _leftRotate(x) {
    const y = x.right;
    x.right = y.left;
    if (y.left) y.left.parent = x;
    y.parent = x.parent;
    if (!x.parent) this._root = y;
    else if (x === x.parent.left) x.parent.left = y;
    else x.parent.right = y;
    y.left = x;
    x.parent = y;
    return y;
  }
  _rightRotate(y) {
    const x = y.left;
    y.left = x.right;
    if (x.right) x.right.parent = y;
    x.parent = y.parent;
    if (!y.parent) this._root = x;
    else if (y === y.parent.left) y.parent.left = x;
    else y.parent.right = x;
    x.right = y;
    y.parent = x;
    return x;
  }
  _removeFixup(x, xParent) {
    while (x !== this._root && (!x || x.color === "black")) {
      if (x === xParent.left) {
        let w = xParent.right;
        if (w.color === "red") {
          w.color = "black";
          xParent.color = "red";
          this._leftRotate(xParent);
          w = xParent.right;
        }
        if ((!w.left || w.left.color === "black") && (!w.right || w.right.color === "black")) {
          w.color = "red";
          x = xParent;
          xParent = x.parent;
        } else {
          if (!w.right || w.right.color === "black") {
            w.left.color = "black";
            w.color = "red";
            this._rightRotate(w);
            w = xParent.right;
          }
          w.color = xParent.color;
          xParent.color = "black";
          if (w.right) w.right.color = "black";
          this._leftRotate(xParent);
          x = this._root;
          xParent = x.parent;
        }
      } else {
        let w = xParent.left;
        if (w.color === "red") {
          w.color = "black";
          xParent.color = "red";
          this._rightRotate(xParent);
          w = xParent.left;
        }
        if ((!w.right || w.right.color === "black") && (!w.left || w.left.color === "black")) {
          w.color = "red";
          x = xParent;
          xParent = x.parent;
        } else {
          if (!w.left || w.left.color === "black") {
            w.right.color = "black";
            w.color = "red";
            this._leftRotate(w);
            w = xParent.left;
          }
          w.color = xParent.color;
          xParent.color = "black";
          if (w.left) w.left.color = "black";
          this._rightRotate(xParent);
          x = this._root;
          xParent = x.parent;
        }
      }
    }
    if (x) x.color = "black";
  }
}

class Motion {
  constructor(callsign, posOne, posTwo) {
    this.callsign = callsign;
    this.posOne = posOne;
    this.posTwo = posTwo;
  }
  delta() { return this.posTwo.minus(this.posOne); }
  findIntersection(other) {
    const init1 = this.posOne;
    const init2 = other.posOne;
    const vec1 = this.delta();
    const vec2 = other.delta();
    const radius = PROXIMITY_RADIUS;
    const a = vec2.minus(vec1).squaredMagnitude();
    if (a !== 0.0) {
      const b = 2.0 * init1.minus(init2).dot(vec1.minus(vec2));
      const c = -radius * radius + init2.minus(init1).squaredMagnitude();
      const discr = b * b - 4.0 * a * c;
      if (discr < 0.0) return null;
      const v1 = (-b - Math.sqrt(discr)) / (2.0 * a);
      const v2 = (-b + Math.sqrt(discr)) / (2.0 * a);
      if (v1 <= v2 && ((v1 <= 1.0 && 1.0 <= v2) || (v1 <= 0.0 && 0.0 <= v2) || (0.0 <= v1 && v2 <= 1.0))) {
        const v = v1 <= 0.0 ? 0.0 : v1;
        const result1 = init1.plus(vec1.times(v));
        const result2 = init2.plus(vec2.times(v));
        const result = result1.plus(result2).times(0.5);
        if (result.x >= MIN_X && result.x <= MAX_X &&
            result.y >= MIN_Y && result.y <= MAX_Y &&
            result.z >= MIN_Z && result.z <= MAX_Z) {
          return result;
        }
      }
      return null;
    }
    const dist = init2.minus(init1).magnitude();
    return dist <= radius ? init1.plus(init2).times(0.5) : null;
  }
}

const HORIZONTAL = new Vector2D(GOOD_VOXEL_SIZE, 0.0);
const VERTICAL = new Vector2D(0.0, GOOD_VOXEL_SIZE);

function voxelHash(position) {
  const xDiv = (position.x / GOOD_VOXEL_SIZE) | 0;
  const yDiv = (position.y / GOOD_VOXEL_SIZE) | 0;
  let rx = GOOD_VOXEL_SIZE * xDiv;
  let ry = GOOD_VOXEL_SIZE * yDiv;
  if (position.x < 0.0) rx -= GOOD_VOXEL_SIZE;
  if (position.y < 0.0) ry -= GOOD_VOXEL_SIZE;
  return new Vector2D(rx, ry);
}

function drawMotionOnVoxelMap(voxelMap, motion) {
  const seen = new RedBlackTree();
  function putIntoMap(voxel) {
    let arr = voxelMap.get(voxel);
    if (!arr) {
      arr = [];
      voxelMap.put(voxel, arr);
    }
    arr.push(motion);
  }
  function isInVoxel(voxel) {
    if (voxel.x > MAX_X || voxel.x < MIN_X || voxel.y > MAX_Y || voxel.y < MIN_Y) return false;
    const init = motion.posOne;
    const fin = motion.posTwo;
    const vs = GOOD_VOXEL_SIZE;
    const r = PROXIMITY_RADIUS / 2.0;
    const vx = voxel.x, x0 = init.x, xv = fin.x - init.x;
    const vy = voxel.y, y0 = init.y, yv = fin.y - init.y;
    let lowX = xv === 0.0 ? 0.0 : (vx - r - x0) / xv;
    let highX = xv === 0.0 ? 0.0 : (vx + vs + r - x0) / xv;
    if (xv < 0.0) { const t = lowX; lowX = highX; highX = t; }
    let lowY = yv === 0.0 ? 0.0 : (vy - r - y0) / yv;
    let highY = yv === 0.0 ? 0.0 : (vy + vs + r - y0) / yv;
    if (yv < 0.0) { const t = lowY; lowY = highY; highY = t; }
    const inX = xv === 0.0
      ? (vx <= x0 + r && x0 - r <= vx + vs)
      : ((lowX <= 1.0 && 1.0 <= highX) || (lowX <= 0.0 && 0.0 <= highX) || (0.0 <= lowX && highX <= 1.0));
    const inY = yv === 0.0
      ? (vy <= y0 + r && y0 - r <= vy + vs)
      : ((lowY <= 1.0 && 1.0 <= highY) || (lowY <= 0.0 && 0.0 <= highY) || (0.0 <= lowY && highY <= 1.0));
    const overlap = xv === 0.0 || yv === 0.0 ||
      (lowY <= highX && highX <= highY) ||
      (lowY <= lowX && lowX <= highY) ||
      (lowX <= lowY && highY <= highX);
    return inX && inY && overlap;
  }
  function recurse(nextVoxel) {
    if (!isInVoxel(nextVoxel)) return;
    if (seen.put(nextVoxel, true)) return;
    putIntoMap(nextVoxel);
    recurse(nextVoxel.minus(HORIZONTAL));
    recurse(nextVoxel.plus(HORIZONTAL));
    recurse(nextVoxel.minus(VERTICAL));
    recurse(nextVoxel.plus(VERTICAL));
    recurse(nextVoxel.minus(HORIZONTAL).minus(VERTICAL));
    recurse(nextVoxel.minus(HORIZONTAL).plus(VERTICAL));
    recurse(nextVoxel.plus(HORIZONTAL).minus(VERTICAL));
    recurse(nextVoxel.plus(HORIZONTAL).plus(VERTICAL));
  }
  recurse(voxelHash(motion.posOne));
}

function reduceCollisionSet(motions) {
  const voxelMap = new RedBlackTree();
  for (let i = 0; i < motions.length; i++) drawMotionOnVoxelMap(voxelMap, motions[i]);
  const result = [];
  voxelMap.forEach((_k, value) => {
    if (value.length > 1) result.push(value);
  });
  return result;
}

class CollisionDetector {
  constructor() { this._state = new RedBlackTree(); }
  handleNewFrame(frame) {
    const motions = [];
    const seen = new RedBlackTree();
    for (let i = 0; i < frame.length; i++) {
      const aircraft = frame[i];
      let oldPosition = this._state.put(aircraft.callsign, aircraft.position);
      const newPosition = aircraft.position;
      seen.put(aircraft.callsign, true);
      if (!oldPosition) oldPosition = newPosition;
      motions.push(new Motion(aircraft.callsign, oldPosition, newPosition));
    }
    const toRemove = [];
    this._state.forEach((callsign) => {
      if (!seen.get(callsign)) toRemove.push(callsign);
    });
    for (let i = 0; i < toRemove.length; i++) this._state.remove(toRemove[i]);
    const allReduced = reduceCollisionSet(motions);
    const collisions = [];
    for (let r = 0; r < allReduced.length; r++) {
      const reduced = allReduced[r];
      for (let i = 0; i < reduced.length; i++) {
        const m1 = reduced[i];
        for (let j = i + 1; j < reduced.length; j++) {
          const m2 = reduced[j];
          const pos = m1.findIntersection(m2);
          if (pos) collisions.push({ aircraftA: m1.callsign, aircraftB: m2.callsign, position: pos });
        }
      }
    }
    return collisions;
  }
}

class Simulator {
  constructor(numAircraft) {
    this._aircraft = [];
    for (let i = 0; i < numAircraft; i++) this._aircraft.push(new CallSign("foo" + i));
  }
  simulate(time) {
    const frame = [];
    const cosT = Math.cos(time);
    const sinT = Math.sin(time);
    for (let i = 0; i < this._aircraft.length; i += 2) {
      frame.push({ callsign: this._aircraft[i], position: new Vector3D(time, cosT * 2.0 + i * 3.0, 10.0) });
      frame.push({ callsign: this._aircraft[i + 1], position: new Vector3D(time, sinT * 2.0 + i * 3.0, 10.0) });
    }
    return frame;
  }
}

const simulator = new Simulator(1000);
let count = 0;
let sumX = 0.0, sumY = 0.0, sumZ = 0.0;
for (let rep = 0; rep < 4; rep++) {
  const detector = new CollisionDetector();
  for (let i = 0; i < 18; i++) {
    const cols = detector.handleNewFrame(simulator.simulate(i / 10.0));
    for (let k = 0; k < cols.length; k++) {
      count++;
      sumX += cols[k].position.x;
      sumY += cols[k].position.y;
      sumZ += cols[k].position.z;
    }
  }
}
console.log(`${count} ${sumX.toFixed(6)} ${sumY.toFixed(6)} ${sumZ.toFixed(6)}`);
