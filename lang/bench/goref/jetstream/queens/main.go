package main

import "fmt"

const n = 11

func place(board *[n]int, row int) int {
	if row >= n {
		return 1
	}
	placed := board[:row]
	total := 0
	for col := 0; col < n; col++ {
		safe := true
		for i, q := range placed {
			d := q - col
			diff := row - i
			if d == 0 || d == diff || d == -diff {
				safe = false
				break
			}
		}
		if safe {
			board[row] = col
			total += place(board, row+1)
		}
	}
	return total
}

func main() {
	var board [n]int
	fmt.Println(place(&board, 0))
}
