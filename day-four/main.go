package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

// Helper to detemine if a single pattern can work over all chunks
func canElementsMatch(arr []string) bool {
	used := make(map[int]string)

	// Loop over each chunk
	for _, subsect := range arr {
		// Loop over each character
		for idx, char := range strings.Split(subsect, "") {
			// If the char is something distinct from a previous one, they don't match
			if used[idx] != "" && used[idx] != "?" && used[idx] != char && char != "?" {
				return false
			}

			// If the char is not a ?, save it as distinct
			if used[idx] == "?" || used[idx] == "" {
				used[idx] = char
			}
		}
	}

	return true
}

// Helper to chunk string
func chunk(str string, chunkSize int) []string {
	slice := strings.Split(str, "")
	slicedChunks := slices.Collect(slices.Chunk(slice, chunkSize))
	chunks := make([]string, 0)
	for _, el := range slicedChunks {
		chunks = append(chunks, strings.Join(el, ""))
	}

	return chunks
}

//go:embed input.txt
var input string

func main() {
	instructions := 0

	barcodes := strings.Split(input, "\n")
	

	// Iterate over each barcde
	for _, barcode := range barcodes {
		// Iterate over all possible chunk lengths
		for i := 1; i <= len(barcode); i++ {
			if canElementsMatch(chunk(barcode, i)) {
				instructions += i
				break
			}
		}
	}

	// Print part 1 result!
	fmt.Println("Instructions for all barcodes:", instructions)

	instructions = 0
	joined := strings.Join(barcodes, "")

	// Iterate over all chunk lengths
	for i := 1; i <= len(joined); i++ {
		if canElementsMatch(chunk(joined, i)) {
			instructions += i
			break
		}
	}

	// Print part 2 result1
	fmt.Println("Instructions for one long barcode", instructions)
}
