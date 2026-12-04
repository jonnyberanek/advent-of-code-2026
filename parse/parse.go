package parse

import (
	"bufio"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

func assertNull(e error) {
	if e != nil {
		panic(e)
	}
}

func ParseLines(filename string) []string {
	
	// Could be hacky, but simple for now
	_, caller, _, _ := runtime.Caller(1)
	file, err := os.Open(filepath.Join(filepath.Dir(caller), filename))
	
	assertNull(err)
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var lines []string

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return lines
}
