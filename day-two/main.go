package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	// Define the sequence of waypoints
	seq := []string{"r", "o", "y", "g", "b", "v"}
	prog := strings.Split(input, "")
	cur := 0
	dist := 0

	// Loop over each instruction
	for _, inst := range prog {
		// Get how far the robot needs to travel
		jump := ((slices.Index(seq, inst) - cur) + 6) % 6
		// If 0, this means it must loop around one full time
		if jump == 0 {
			jump = 6
		}
		dist += jump
		// Update the current position in the sequence
		cur = dist % 6
	}

	// Print the result!
	fmt.Println("Distance travelled:", dist)

	freq := make(map[string]int)

	for _, inst := range prog {
		freq[inst]++
	}

	// Reset
	cur = 0
	dist = 0

	for range len(prog) {

		// [TODO] - not this
		if freq[seq[cur%6]] > 0 {
			dist += 6
			cur += 6
			freq[seq[cur%6]]--
		} else if freq[seq[(cur+5)%6]] > 0 {
			dist += 5
			cur += 5
			freq[seq[cur%6]]--
		} else if freq[seq[(cur+4)%6]] > 0 {
			dist += 4
			cur += 4
			freq[seq[cur%6]]--
		} else if freq[seq[(cur+3)%6]] > 0 {
			dist += 3
			cur += 3
			freq[seq[cur%6]]--
		} else if freq[seq[(cur+2)%6]] > 0 {
			dist += 2
			cur += 2
			freq[seq[cur%6]]--
		} else if freq[seq[(cur+1)%6]] > 0 {
			dist += 1
			cur += 1
			freq[seq[cur%6]]--
		}
	}

	// Print the result in shame
	fmt.Println("Longer distance travelled:", dist)
}
