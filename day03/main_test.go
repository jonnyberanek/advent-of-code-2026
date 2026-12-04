package main

import (
	"jonnyberanek/aoc2026/test"
	"strings"
	"testing"
)

func TestLinesToTrees(t *testing.T) {
	test.AssertDeepEquals(
		t,
		[][]bool {
			{true, false, true},
			{false, true, false},
			{false, true, true},
		},
		linesToTrees(
			strings.Split(`#.#
.#.
.##`, "\n"),
		),
	)
}

func TestSolve1_1(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`#.###
.##.#
##.##
.#.#.
.##.#`,
			"\n",
		),
	)

	test.AssertEquals(t, 1, solve1(input))
}

func TestSolve1_2(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`#..#
.##.
.##.
#..#`,
			"\n",
		),
	)

	test.AssertEquals(t, 2, solve1(input))
}

func TestSolve1_5(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`#.#.#
.....
#.#.#
.....
#.#.#`,
			"\n",
		),
	)

	test.AssertEquals(t, 5, solve1(input))
}


func TestSolve1_30(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`#####
#####
#####
#####
#####`,
			"\n",
		),
	)

	test.AssertEquals(t, 30, solve1(input))
}

func TestSolve2_1a(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`.#...
....#
.....
#....
...#.`,
			"\n",
		),
	)

	test.AssertEquals(t, 1, solve2(input))
}

func TestSolve2_1b(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`..#..
.....
#...#
.....
..#..`,
			"\n",
		),
	)

	test.AssertEquals(t, 1, solve2(input))
}

func TestSolve2_1c(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`....#..
.......
#......
.......
......#
.......
..#....`,
			"\n",
		),
	)

	test.AssertEquals(t, 1, solve2(input))
}

func TestSolve2_6a(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			"\n",
		),
	)

	test.AssertEquals(t, 6, solve2(input))
}

func TestSolve2_6b(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			"\n",
		),
	)

	test.AssertEquals(t, 6, solve2(input))
}

func TestSolve2_5(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`#.###
.##.#
##.##
.#.#.
.##.#`,
			"\n",
		),
	)

	test.AssertEquals(t, 5, solve2(input))
}

func TestSolve2_196(t *testing.T) {

	input := linesToTrees(
		strings.Split(
			`#######
#######
#######
#######
#######
#######
#######`,
			"\n",
		),
	)

	test.AssertEquals(t, 196, solve2(input))
}
