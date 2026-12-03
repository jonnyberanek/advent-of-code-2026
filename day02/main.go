package main

import (
	"jonnyberanek/aoc2026/parse"
	"jonnyberanek/aoc2026/solve"
	"strings"
)

const waypoints = "roygbv"

func solve1(path string) int {
	currentIndex := 0
	totalDistance := 0
	for i := range path {	
		endIndex := strings.IndexByte(waypoints, path[i])
		dist := endIndex - currentIndex
		// Non-positive = a loop, add the waypoint size
		if dist <= 0 {
			dist = len(waypoints) + dist
		}

		totalDistance += dist

		currentIndex = endIndex
	}
	
	return totalDistance
}

const optimalOrder = "rvbgyo"
func solve2(path string) int {
	total := 0

	counts := make([]int, len(waypoints))
	var actualOrder strings.Builder
	// Essentially: "collapse" duplicates (6 * num duplicates)
	//  then generate a path for non dupes and use solve1()
	for i, r := range optimalOrder {
		counts[i] = strings.Count(path, string(optimalOrder[i]))

		if counts[i] > 0 {
			total += (counts[i] - 1) * len(waypoints)
			actualOrder.WriteRune(r)
		}
	}

	total += solve1(actualOrder.String())

	return total
}

func prepareData(filename string) string {
	return parse.ParseLines(filename)[0]
}

func main() {
	solve.Run(prepareData, solve1, solve2)
}
