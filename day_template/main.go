package main

import (
	"jonnyberanek/aoc2026/parse"
	"jonnyberanek/aoc2026/solve"
)

func solve1(data int) int {
	return data
}

func solve2(data int) int {
	return data
}

func prepareData(filename string) int {
	return len(parse.ParseLines(filename))
}

func main() {
	solve.Run(prepareData, solve1, solve2)
}
