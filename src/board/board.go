package board

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// dimulai dari tipe data, pembuatan Board, logika peletakan queen,
// logika pengecekan goal, logika eksekusi final, dan dua jenis metode ke string

type Coordinate struct {
	Row int
	Col int
}

type Square struct {
	coord Coordinate
	zone  rune
	queen bool
}

type Board struct {
	N       int
	squares [][]Square
}

// Ada pemisahan antara Board dan BoardState yang mirip dengan Image dan Container pada Docker
// Board mirip seperti Image sehingga fungsi yang melakukan perubahan (mutable) akan diisolasi pada BoardState (mirip seperti COntainer)
type BoardState Board

func MakeBoard(scannedBoard []string) Board {
	var squares [][]Square
	zoneCount := make(map[rune]int)
	N := 0
	for row_idx, row := range scannedBoard {
		var rows []Square
		for col_idx, col := range row {
			rows = append(rows, Square{
				coord: Coordinate{
					Col: col_idx,
					Row: row_idx},
				zone:  col,
				queen: false})
			zoneCount[col] = zoneCount[col] + 1
		}
		if len(rows) != len(scannedBoard) {
			panic("Board is not NxN")
		}
		squares = append(squares, rows)
		N = row_idx
	}
	if len(zoneCount) != N+1 {
		panic("Board doesn't have the correct amount of zones")
	}
	b := Board{N: N + 1, squares: squares}
	return b
}

func (b *Board) placeQueens(queens []Coordinate) BoardState {
	squares := make([][]Square, len(b.squares))

	for i := range b.squares {
		squares[i] = make([]Square, len(b.squares))
		copy(squares[i], b.squares[i])
	}

	boardState := BoardState{N: b.N, squares: squares}
	for _, queen_coord := range queens {
		boardState.squares[queen_coord.Row][queen_coord.Col].queen = true
	}
	return boardState
}

func (b *BoardState) isSolved() bool {
	// cek row, col, zona, dan jumlah queen
	row_place := make(map[int]bool)
	col_place := make(map[int]bool)
	zones := make(map[rune]bool)
	queens := 0

	for row_idx, row := range b.squares {
		for col_idx, square := range row {
			if square.queen {
				// jika queen, cek row, col, zona, dan tetangga
				queens++
				collision := row_place[row_idx] || col_place[col_idx] || zones[square.zone] || hasDiagonalCollision(row_idx, col_idx, (*Board)(b))
				if collision {
					return false
				}
				row_place[row_idx] = true
				col_place[col_idx] = true
				zones[square.zone] = true
			}
		}
	}
	return len(row_place) == b.N && len(col_place) == b.N && len(zones) == b.N && queens == b.N
}

func hasDiagonalCollision(row, col int, board *Board) bool {
	// hanya cek tetangga queen diagonal karena row, column, dan zona sudah ditangani
	var kiriatas, kiribawah, kananatas, kananbawah bool
	if row-1 >= 0 {
		if col-1 >= 0 {
			kiriatas = board.squares[row-1][col-1].queen
		}
		if col+1 < board.N {
			kananatas = board.squares[row-1][col+1].queen
		}
	}
	if row+1 < board.N {
		if col-1 >= 0 {
			kiribawah = board.squares[row+1][col-1].queen
		}
		if col+1 < board.N {
			kananbawah = board.squares[row+1][col+1].queen
		}
	}
	return kiriatas || kiribawah || kananatas || kananbawah
}

func (b *Board) Execute(steps [][]Coordinate, OUTPUT_PATH string, OUTPUT_INTERVAL int, startTime time.Time) {
	// Fungsi ini bersifat agnostik terhadap strategi dan hanya mengikuti steps (konfigurasi queen) yang diterima

	for idx, step := range steps {
		state := b.placeQueens(step)
		if idx%OUTPUT_INTERVAL == 0 {
			fmt.Println(state)
			fmt.Println()
		}
		if state.isSolved() {
			elapsed := time.Since(startTime)

			// Output layar
			screen_out := fmt.Sprintf("%s\n", state.String())
			waktu := fmt.Sprintf("Waktu pencarian: %d ms", elapsed.Milliseconds())
			kasus := fmt.Sprintf("Banyak kasus yang ditinjau: %d kasus", idx+1)
			prompt := "Apakah Anda ingin menyimpan solusi? (y jika Ya): "

			final := strings.Join([]string{screen_out, waktu, kasus, prompt}, "\n")
			fmt.Println(final)

			// menerima prompt user
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(answer)

			if answer == "y" || answer == "Y" {
				// menggunakan format output file
				file_out := state.OutputString()
				os.WriteFile(OUTPUT_PATH, []byte(file_out), 0644)
				fmt.Printf("Output berhasil disimpan di %s.\n", OUTPUT_PATH)
			} else {
				fmt.Println("Output tidak disimpan.")
			}
			return
		}
	}
	fmt.Println("Solusi tidak ditemukan.")
}

func (b BoardState) String() string {
	// Karena rasio tinggi dengan lebar font monospace 2:1, tambahkan spasi agar bentuknya square.
	var output string
	for _, y := range b.squares {
		for _, a := range y {
			if a.queen {
				output = strings.Join([]string{output, "# "}, "")
			} else {
				output = strings.Join([]string{output, fmt.Sprintf("%c ", a.zone)}, "")
			}
		}
		output = strings.Join([]string{output, "\n"}, "")
	}
	output = strings.TrimSpace(output)
	return output
}

func (b BoardState) OutputString() string {
	// Asumsi output yang diminta di file output harus sesuai persis seperti contoh
	var output string
	for _, y := range b.squares {
		for _, a := range y {
			if a.queen {
				output = strings.Join([]string{output, "#"}, "")
			} else {
				output = strings.Join([]string{output, fmt.Sprintf("%c", a.zone)}, "")
			}
		}
		output = strings.Join([]string{output, "\n"}, "")
	}
	output = strings.TrimSpace(output)
	return output
}
