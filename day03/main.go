package main

import (
	"jonnyberanek/aoc2026/parse"
	"jonnyberanek/aoc2026/solve"
)

func prepareData(filename string) [][]bool {
	lines := parse.ParseLines(filename)
	
	return linesToTrees(lines)
}

func linesToTrees(lines []string) [][]bool {
	var trees [][]bool

	for i, line := range lines {
		trees = append(trees, make([]bool, len(line)))
		for j, r := range line {
			trees[i][j] = r == '#'
		}
	}

	return trees
}

func solve1(trees [][]bool) int {
	count := 0

	for y, treeLine := range trees {
		if y == len(trees) - 1 {
			continue
		}
		for x, isTLTree := range treeLine {
			if !isTLTree || x == len(treeLine) - 1 {
				continue
			}
			for x2 := x+1; x2 < len(treeLine); x2++ {
				if !treeLine[x2] {
					continue
				}
				y2 := (x2 - x) + y
				if y2 >= len(trees) {
					continue
				}
				if trees[y2][x] && trees[y2][x2] {
					count += 1
				}
			}
		}
	}

	return count
}

type Point struct {
	x, y int
}

func solve2(trees [][]bool) int {
	count := 0

	// Check point, if anything is to the >x and >=y this will be TL corner

	for yTL, treeLine := range trees {
		if yTL == len(trees) - 1 {
			continue
		}
		for xTL, isTLTree := range treeLine {
			// If is tree, this is considered top-left point
			if !isTLTree || xTL == len(treeLine) - 1 {
				continue
			}
			for xTR := xTL+1; xTR < len(treeLine); xTR++ {
				for yTR := yTL; yTR < len(trees); yTR++ {
					// If is tree, this is considered top-right point
					if !trees[yTR][xTR] {
						continue
					}
					// log.Println(xTL, yTL, xTR, yTR)
					posBL := Point{
						xTL - (yTR - yTL),
						yTL + (xTR - xTL),
					}
					posBR := Point{
						xTR - (yTR - yTL),
						yTR + (xTR - xTL),
					}
					if posBL.x < 0 ||
						posBL.x >= len(treeLine) ||
						posBL.y < 0 ||
						posBL.y >= len(treeLine) ||
						posBR.x < 0 ||
						posBR.x >= len(treeLine) ||
						posBR.y < 0 ||
						posBR.y >= len(treeLine) {

							continue
					}
					if trees[posBL.y][posBL.x] && trees[posBR.y][posBR.x] {
						count += 1
					}
				}
			}
		}
	}

	return count
}

func main() {
	solve.Run(prepareData, solve1, solve2)
}
