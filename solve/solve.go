package solve

import (
	"fmt"
	"os"
	"strconv"
)

type Solve[I any, O any] func(I) O

func Run[I any, O any](prepareData func(filename string) I, solveFns ...Solve[I, O]) {
	args := os.Args

	if len(args) < 2 {
		panic("Provide which solution you are running (1 or 2). Example: `go run . --test 2`")
	}
	sol, err := strconv.Atoi(args[1])
	if err != nil || sol < 1 || sol > 2 {
		panic("Provide which solution you are running (1 or 2). Example: `go run . --test 2`")
	}
	sol -= 1 // Since solutions are 0-indexed

	value := solveFns[sol](prepareData("real.txt"))

	fmt.Printf("Value is %v\n", value)
}
