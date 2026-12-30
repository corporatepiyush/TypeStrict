package main

import "fmt"

const (
	idIdle     = 0
	idWorker   = 1
	idHandlerA = 2
	idHandlerB = 3
	idDeviceA  = 4
	idDeviceB  = 5

	kindDevice = 0
	kindWork   = 1
	dataSize   = 4

	taskIdle    = 0
	taskWorker  = 1
	taskHandler = 2
	taskDevice  = 3

	noPacket = -1
)

type packet struct {
	link int
	id   int
	kind int
	a1   int
	a2   [dataSize]int
}

func appendPacket(pkts *[8]packet, queue, p int) int {
	pkts[p].link = noPacket
	if queue == noPacket {
		return p
	}
	cur := queue
	for pkts[cur].link != noPacket {
		cur = pkts[cur].link
	}
	pkts[cur].link = p
	return queue
}

type tcb struct {
	id      int
	pri     int
	queue   int
	pending bool
	waiting bool
	held    bool
	kind    int

	// Task-specific state (flat fields avoid interface dispatch and heap allocs).
	v1   int
	v2   int
	work int
	dev  int
}

func simulate(count int) (queued, holds int) {
	pkts := [8]packet{
		0: {link: noPacket, id: idWorker, kind: kindWork},
		1: {link: 0, id: idWorker, kind: kindWork},

		2: {link: noPacket, id: idDeviceA, kind: kindDevice},
		3: {link: 2, id: idDeviceA, kind: kindDevice},
		4: {link: 3, id: idDeviceA, kind: kindDevice},

		5: {link: noPacket, id: idDeviceB, kind: kindDevice},
		6: {link: 5, id: idDeviceB, kind: kindDevice},
		7: {link: 6, id: idDeviceB, kind: kindDevice},
	}

	tasks := [6]tcb{
		idIdle:     {id: idIdle, pri: 0, queue: noPacket, kind: taskIdle, v1: 1, v2: count, work: noPacket, dev: noPacket},
		idWorker:   {id: idWorker, pri: 1000, queue: 1, pending: true, waiting: true, kind: taskWorker, v1: idHandlerA, v2: 0, work: noPacket, dev: noPacket},
		idHandlerA: {id: idHandlerA, pri: 2000, queue: 4, pending: true, waiting: true, kind: taskHandler, work: noPacket, dev: noPacket},
		idHandlerB: {id: idHandlerB, pri: 3000, queue: 7, pending: true, waiting: true, kind: taskHandler, work: noPacket, dev: noPacket},
		idDeviceA:  {id: idDeviceA, pri: 4000, queue: noPacket, waiting: true, kind: taskDevice, work: noPacket, dev: noPacket},
		idDeviceB:  {id: idDeviceB, pri: 5000, queue: noPacket, waiting: true, kind: taskDevice, work: noPacket, dev: noPacket},
	}

	post := func(curID, p int) int {
		targetID := pkts[p].id
		if targetID < 0 || targetID >= len(tasks) {
			return -1
		}
		queued++
		pkts[p].link = noPacket
		pkts[p].id = curID
		target := &tasks[targetID]
		if target.queue == noPacket {
			target.queue = p
			target.pending = true
			if target.pri > tasks[curID].pri {
				return targetID
			}
			return curID
		}
		target.queue = appendPacket(&pkts, target.queue, p)
		return curID
	}

	cur := idDeviceB
	for cur >= 0 {
		t := &tasks[cur]
		if t.held || (!t.pending && t.waiting) {
			cur--
			continue
		}
		p := noPacket
		if t.waiting && t.pending {
			p = t.queue
			t.queue = pkts[p].link
			t.pending = t.queue != noPacket
			t.waiting = false
		}
		switch t.kind {
		case taskIdle:
			t.v2--
			if t.v2 == 0 {
				holds++
				t.held = true
				cur--
			} else if t.v1&1 == 0 {
				t.v1 >>= 1
				target := &tasks[idDeviceA]
				target.held = false
				if target.pri > t.pri {
					cur = idDeviceA
				}
			} else {
				t.v1 = (t.v1 >> 1) ^ 0xd008
				target := &tasks[idDeviceB]
				target.held = false
				if target.pri > t.pri {
					cur = idDeviceB
				}
			}

		case taskWorker:
			if p == noPacket {
				t.waiting = true
			} else {
				if t.v1 == idHandlerA {
					t.v1 = idHandlerB
				} else {
					t.v1 = idHandlerA
				}
				pkt := &pkts[p]
				pkt.id = t.v1
				pkt.a1 = 0
				for i := 0; i < dataSize; i++ {
					t.v2++
					if t.v2 > 26 {
						t.v2 = 1
					}
					pkt.a2[i] = t.v2
				}
				cur = post(cur, p)
			}

		case taskHandler:
			if p != noPacket {
				if pkts[p].kind == kindWork {
					t.work = appendPacket(&pkts, t.work, p)
				} else {
					t.dev = appendPacket(&pkts, t.dev, p)
				}
			}
			if t.work != noPacket {
				workPkt := &pkts[t.work]
				c := workPkt.a1
				if c < dataSize {
					if t.dev != noPacket {
						v := t.dev
						t.dev = pkts[v].link
						pkts[v].a1 = workPkt.a2[c]
						workPkt.a1 = c + 1
						cur = post(cur, v)
						continue
					}
				} else {
					v := t.work
					t.work = workPkt.link
					cur = post(cur, v)
					continue
				}
			}
			t.waiting = true

		case taskDevice:
			if p == noPacket {
				if t.dev == noPacket {
					t.waiting = true
				} else {
					v := t.dev
					t.dev = noPacket
					cur = post(cur, v)
				}
			} else {
				t.dev = p
				holds++
				t.held = true
				cur--
			}
		}
	}
	return queued, holds
}

func main() {
	var queued, holds int
	for i := 0; i < 20; i++ {
		queued, holds = simulate(10000)
	}
	fmt.Printf("%d %d\n", queued, holds)
}
