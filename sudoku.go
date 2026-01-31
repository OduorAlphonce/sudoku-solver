package main

import (
	"fmt"
	"os"
)

var board [9][9]byte

// --- validation
func valid(b [9][9]byte) bool {
	// check rows and columns
	for i := 0; i < 9; i++ {
		var row, col [10]bool
		for j := 0; j < 9; j++ {
			if d := b[i][j]; d >= '1' && d <= '9' {
				if row[d-'0'] {
					return false
				}
				row[d-'0'] = true
			}
			if d := b[j][i]; d >= '1' && d <= '9' {
				if col[d-'0'] {
					return false
				}
				col[d-'0'] = true
			}
		}
	}
	// check 3x3 subgrids
	for br := 0; br < 9; br += 3 {
		for bc := 0; bc < 9; bc += 3 {
			var seen [10]bool
			for r := br; r < br+3; r++ {
				for c := bc; c < bc+3; c++ {
					if d := b[r][c]; d >= '1' && d <= '9' {
						if seen[d-'0'] {
							return false
						}
						seen[d-'0'] = true
					}
				}
			}
		}
	}
	return true
}

// ---solver
func solve(b *[9][9]byte, sol *[9][9]byte, count *int) {
	if *count > 1 {
		return
	}
	r, c, found := findEmpty(b)
	if !found {
		*count++
		if *count == 1 {
			*sol = *b
		}
		return
	}
	for d := byte('1'); d <= '9'; d++ {
		if canPlace(*b, r, c, d) {
			b[r][c] = d
			solve(b, sol, count)
			b[r][c] = '.'
		}
	}
}

func findEmpty(b *[9][9]byte) (int, int, bool) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if b[i][j] == '.' {
				return i, j, true
			}
		}
	}
	return 0, 0, false
}

func canPlace(b [9][9]byte, r, c int, d byte) bool {
	for i := 0; i < 9; i++ {
		if b[r][i] == d || b[i][c] == d {
			return false
		}
	}
	br, bc := (r/3)*3, (c/3)*3
	for i := br; i < br+3; i++ {
		for j := bc; j < bc+3; j++ {
			if b[i][j] == d {
				return false
			}
		}
	}
	return true
}

// --- print
func printBoard(b [9][9]byte) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if j > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%c", b[i][j])
		}
		fmt.Println()
	}
	fmt.Println()
}

func main() {
	args := os.Args[1:]
	if len(args) != 9 {
		fmt.Println("Error")
		return
	}

	board := &board
	for i := 0; i < 9; i++ {
		if len(args[i]) != 9 {
			fmt.Println("Error")
			return
		}
		for j := 0; j < 9; j++ {
			ch := args[i][j]
			if ch == '.' || ('1' <= ch && ch <= '9') {
				board[i][j] = ch
			} else {
				fmt.Println("Error")
				return
			}
		}
	}
	if !valid(*board) {
		fmt.Println("Error")
		return
	}

	var sol [9][9]byte
	count := 0
	solve(board, &sol, &count)

	if count != 1 {
		fmt.Println("Error")
	} else {
		printBoard(sol)
	}
}
