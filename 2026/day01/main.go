package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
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

	// part 1

	ids := map[string]int{}
	for _, id := range strings.Fields(input) {
		ids[id]++
	}

	keys := []string{}
	for id := range ids {
		keys = append(keys, id)
	}

	sort.Slice(keys, func(i, j int) bool {
		if ids[keys[i]] != ids[keys[j]] {
			return ids[keys[i]] > ids[keys[j]]
		}
		return keys[i] < keys[j]
	})

	result := 1
	for _, k := range keys[:3] {
		n, err := strconv.Atoi(k)
		if err != nil {
			log.Fatal(err)
		}
		result *= n
	}
	fmt.Println("Part 1:", result)

	// part 2

	leastresult := 1
	for _, k := range keys[len(keys)-3:] {
		n, err := strconv.Atoi(k)
		if err != nil {
			log.Fatal(err)
		}
		leastresult *= n
	}
	fmt.Println("Part 2:", leastresult)
}
