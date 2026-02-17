package strategy

import "github.com/dasarpemrograman/sudoqueen/src/board"

type Strategy interface {
	GetPlan(board board.Board) [][]board.Coordinate
}
