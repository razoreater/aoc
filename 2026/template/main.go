package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	path := flag.String("input", "input.txt", "path to puzzle input")
	flag.Parse()

	raw, err := os.ReadFile(*path)
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimRight(string(raw), "\n")
	_ = input

	// TODO: part 1
	fmt.Println("Part 1:")

	// TODO: part 2
	fmt.Println("Part 2:")
}
