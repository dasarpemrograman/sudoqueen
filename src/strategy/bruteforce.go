package strategy

import "github.com/dasarpemrograman/sudoqueen/src/board"

type BruteForce struct{}

func (b *BruteForce) GetPlan(bo board.Board) [][]board.Coordinate {
	// Diadaptasi dari algoritma permutasi buku Guide to Competitive Programming oleh Laaksonen
	// A. Laaksonen, Guide to competitive programming: learning and improving algorithms through contests, Third edition. Cham: Springer Nature Switzerland, 2024.
	var permutations [][](board.Coordinate)
	chosen := make([]bool, bo.N)
	var permutation []board.Coordinate
	var recursive func(n int)

	recursive = func(n int) {
		if n == bo.N {
			temp := make([]board.Coordinate, len(permutation))
			copy(temp, permutation)
			permutations = append(permutations, temp)
		} else {
			for i := range bo.N {
				if chosen[i] {
					continue
				}
				chosen[i] = true
				permutation = append(permutation, board.Coordinate{Row: n, Col: i})
				recursive(n + 1)
				chosen[i] = false
				permutation = permutation[:n]
			}
		}

	}
	recursive(0)
	return permutations
}
