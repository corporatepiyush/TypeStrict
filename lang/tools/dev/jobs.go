// How many programs to have in hand at once: half as many again as there are processors, since
// each waits on the disk and on processes starting, and no more than the memory holds. A sandbox is often a small slice of a large machine, so what
// counts is what this process may use, not what the machine has.
package main

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// perJob is the memory one program takes at its worst: `go build`, or the compiler and the
// TypeScript checker together, and room to spare. Measured at 200 to 300 MB on the largest.
const perJob = 400 << 20

// workers is how many programs are in hand at once. JOBS overrides it.
var workers = jobs()

// jobs is JOBS, or the lesser of one and a half times the processors this process may use and
// what its memory holds.
// GOMAXPROCS, unlike NumCPU, knows a container's share of the processors.
func jobs() int {
	if n, err := strconv.Atoi(os.Getenv("JOBS")); err == nil && n > 0 {
		return n
	}
	processors := runtime.GOMAXPROCS(0)
	n := processors + processors/2
	if free := memory(); free > 0 {
		n = min(n, int(free/perJob))
	}
	return max(n, 1)
}

// readNumber reads a file that holds one number, or a line of `/proc/meminfo`; 0 when it cannot.
func readNumber(path, label string) int64 {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		rest, ok := strings.CutPrefix(line, label)
		if !ok {
			continue
		}
		if fields := strings.Fields(rest); len(fields) > 0 {
			n, err := strconv.ParseInt(fields[0], 10, 64)
			if err == nil {
				return n
			}
		}
	}
	return 0
}

// memory is the bytes this process may still use, or 0 when the system does not say.
func memory() int64 {
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("sysctl", "-n", "hw.memsize").Output()
		if err != nil {
			return 0
		}
		total, _ := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
		return total / 2 // the rest is for what else the machine is doing
	}
	free := readNumber("/proc/meminfo", "MemAvailable:") * 1024
	// a container's own limit, in either form of control groups; "max" reads as none
	for _, group := range [][2]string{
		{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory.current"},
		{"/sys/fs/cgroup/memory/memory.limit_in_bytes", "/sys/fs/cgroup/memory/memory.usage_in_bytes"},
	} {
		if limit := readNumber(group[0], ""); limit > 0 {
			if left := limit - readNumber(group[1], ""); free == 0 || left < free {
				free = max(left, 1)
			}
		}
	}
	return free
}
