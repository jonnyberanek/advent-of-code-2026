package main

import (
	"flag"
	"fmt"
	"jonnyberanek/aoc2026/parse"
	"sort"
	"strconv"
)

type Pair struct {
	Key   int
	Value int
}

func solve1(ids []int) int {
	counts := prepare(ids)

	sort.Slice(counts, func(i, j int) bool {
		return counts[i].Value > counts[j].Value
	})

	return counts[0].Key * counts[1].Key * counts[2].Key
}

func solve2(ids []int) int {

	counts := prepare(ids)

	sort.Slice(counts, func(i, j int) bool {
		return counts[i].Value < counts[j].Value
	})

	return counts[0].Key * counts[1].Key * counts[2].Key
}

func prepare(ids []int) []Pair {
	idCount := make(map[int]int)

	for i := range ids {
		id := ids[i]
		if _, ok := idCount[id]; !ok {
			idCount[id] = 0
		}
		idCount[id] += 1
	}

	var idCountSlice []Pair
	for k, v := range idCount {
		idCountSlice = append(idCountSlice, Pair{k, v})
	}

	return idCountSlice
}

func convertLines(lines []string) []int {
	data := make([]int, len(lines))

	for i := range lines {
		num, err := strconv.Atoi(lines[i])
		if err != nil {
			panic(err)
		}
		data[i] = num
	}

	return data
}

const expected1 = 186276
const expected2 = 193050

func main() {

	testPtr := flag.Bool("test", false, "Uses test data and asserts result")

	flag.Parse()

	if len(flag.Args()) < 1 {
		panic("You must state which solution you are using (1 or 2). Example: `go run --test 2`")
	}
	sol, err := strconv.Atoi(flag.Args()[0])
	if err != nil || sol < 1 || sol > 2 {
		panic("You must state which solution you are using (1 or 2). Example: `go run --test 2`")
	}


	filename := "real.txt"
	if *testPtr {
		filename = "test.txt"
	}

	data := convertLines(parse.ParseLines(filename))

	value := 0
	if sol == 1 {
		value = solve1(data)
	} else {
		value = solve2(data)
	}
	
	if *testPtr {
		expected := expected1
		if sol == 2 {
			expected = expected2
		}
		if value != expected {
			panic(fmt.Sprintf("Test failed: %v != %v", value, expected))
		}
		fmt.Println("Test passed :)")
	}

	fmt.Printf("Value is %v\n", value)
}
