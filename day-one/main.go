package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

// Tuple holding a KV pair
type freqPair struct {
	k string
	v int
}

func main() {
	// Read input into a sequence
	lines := strings.Split(input, "\n")
	freq := make(map[string]int)

	// Create the frequency count map
	for _, line := range lines {
		if freq[line] == 0 {
			freq[line] = 1
		} else {
			freq[line] += 1
		}
	}

	pairs := make([]freqPair, 0)
	// Convert the map into a sequence of pairs
	for k, v := range freq {
		pairs = append(pairs, freqPair{k, v})
	}

	// Sort by value
	slices.SortFunc(pairs, func(a freqPair, b freqPair) int {
		return a.v - b.v
	})

	// Get the top 3 in a map (PART 1)
	max := pairs[len(pairs)-3:]

	// Get the bottom 3 in a map (PART 2)
	min := pairs[:3]

	maxProduct := 1
	// Multiply the highest together
	for _, pair := range max {
		n, _ := strconv.Atoi(pair.k)
		maxProduct *= n
	}

	minProduct := 1
	// Multiply lowest together
	for _, pair := range min {
		n, _ := strconv.Atoi(pair.k)
		minProduct *= n
	}

	// Print the result!
	fmt.Println("Product of top 3:", maxProduct)
	fmt.Println("Product of bottom 3:", minProduct)
}
