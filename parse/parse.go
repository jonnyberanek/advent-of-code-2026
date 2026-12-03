package parse

import (
	"bufio"
	"log"
	"os"
)

func assertNull(e error) {
	if e != nil {
		panic(e)
	}
}

// Hello returns a greeting for the named person.
func ParseLines(filename string) []string {
	// Return a greeting that embeds the name in a message.
	file, err := os.Open(filename)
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
