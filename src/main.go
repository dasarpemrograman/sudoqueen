package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/dasarpemrograman/sudoqueen/src/board"
	"github.com/dasarpemrograman/sudoqueen/src/strategy"
	"github.com/joho/godotenv"
)

func main() {
	// load config for enabling IO path and printing interval differences without rebuilding
	godotenv.Load()
	InputFilePath, ok := os.LookupEnv("INPUT_FILENAME")
	if !ok {
		InputFilePath = "input.txt"
	}
	OutputFilePath, ok := os.LookupEnv("OUTPUT_FILENAME")
	if !ok {
		OutputFilePath = "output.txt"
	}
	OutputInterval, ok := os.LookupEnv("INTERVAL")
	if !ok {
		OutputInterval = "1000"
	}

	// process config for safe I/O (masih bisa diakali dengan ../)
	InputFilePath = fmt.Sprintf("test/input/%s", InputFilePath)
	OutputFilePath = fmt.Sprintf("test/output/%s", OutputFilePath)
	interval, err := strconv.Atoi(OutputInterval)
	if err != nil {
		panic(err)
	}

	// read input file
	scanned, err := getFromInput(InputFilePath)
	if err != nil {
		panic(err)
	}

	// strategy can be changed, just add a new one that implements the interface
	strategy := strategy.BruteForce{}

	newBoard := board.MakeBoard(scanned)

	startTime := time.Now()
	permutation := strategy.GetPlan(newBoard)
	newBoard.Execute(permutation, OutputFilePath, interval, startTime)

}

func getFromInput(filepath string) ([]string, error) {
	var scanned []string
	file, err := os.Open(filepath)
	if err != nil {
		return []string{}, err
	}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		scanned = append(scanned, scanner.Text())
	}

	if len(scanned) == 0 {
		return nil, errors.New("Empty file")
	}

	return scanned, nil
}
