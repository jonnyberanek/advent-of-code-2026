package solve

import (
	"fmt"
	"os"
	"strconv"
)

type Solve[I any, O any] func(I) O

func Run[I any, O any](prepareData func(filename string) I, solveFns ...Solve[I, O]) {
	args := os.Args

	sol := 0
	// Only leaving here in case a solution's run time is long
	if len(args) > 1 {
		solArg, err := strconv.Atoi(args[1])
		if err != nil || solArg < 1 || solArg > 2 {
			panic("Solution argument must be '1' or '2' or nothing. Example: `go run . --test 2`")
		}
		sol = solArg
	}
	
	sol -= 1 // Since solutions are 0-indexed

	data := prepareData("real.txt")

	for i, solve := range solveFns {
		if sol == -1 || sol == i {
			fmt.Printf("Part %d: Value is %v\n", i+1, solve(data))
		}	
	}	
}
