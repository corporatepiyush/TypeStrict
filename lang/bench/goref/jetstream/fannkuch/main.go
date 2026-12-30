package main

import "fmt"

const size = 9

func main() {
	var p, q, count [size]uint8
	for i := uint8(0); i < size; i++ {
		p[i] = i
		count[i] = i
	}

	r := size
	most := 0
	sum := 0
	turn := 0

	for {
		for ; r != 1; r-- {
			count[r-1] = uint8(r)
		}

		flips := 0
		if q0 := p[0]; q0 != 0 {
			q = p
			for {
				switch q0 {
				case 1:
					q0 = q[1]
					q[1] = 1
				case 2:
					q0 = q[2]
					q[2] = 2
				case 3:
					q0 = q[3]
					q[3] = 3
					q[1], q[2] = q[2], q[1]
				case 4:
					q0 = q[4]
					q[4] = 4
					q[1], q[3] = q[3], q[1]
				case 5:
					q0 = q[5]
					q[5] = 5
					q[1], q[4] = q[4], q[1]
					q[2], q[3] = q[3], q[2]
				case 6:
					q0 = q[6]
					q[6] = 6
					q[1], q[5] = q[5], q[1]
					q[2], q[4] = q[4], q[2]
				case 7:
					q0 = q[7]
					q[7] = 7
					q[1], q[6] = q[6], q[1]
					q[2], q[5] = q[5], q[2]
					q[3], q[4] = q[4], q[3]
				default:
					q0 = q[8]
					q[8] = 8
					q[1], q[7] = q[7], q[1]
					q[2], q[6] = q[6], q[2]
					q[3], q[5] = q[5], q[3]
				}
				flips++
				if q0 == 0 {
					break
				}
			}
		}

		if flips > most {
			most = flips
		}
		if turn&1 == 0 {
			sum += flips
		} else {
			sum -= flips
		}
		turn++

		for r = 1; r < size; r++ {
			first := p[0]
			for i := 0; i < r; i++ {
				p[i] = p[i+1]
			}
			p[r] = first
			count[r]--
			if count[r] > 0 {
				break
			}
		}
		if r == size {
			fmt.Printf("%d %d\n", sum, most)
			return
		}
	}
}
