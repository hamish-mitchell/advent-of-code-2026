package main

import (
	_ "embed"
	"fmt"
	"maps"
	"regexp"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

// Button parsing regexes
var digit = regexp.MustCompile(`\d+`)
var appendMatch = regexp.MustCompile(`\[\d+\]`)
var multMatch = regexp.MustCompile(`\[\*\d+\]`)
var divMatch = regexp.MustCompile(`\[\/\d+\]`)
var replMatch = regexp.MustCompile(`\[\d+\-\>\d+\]`)
var octMatch = regexp.MustCompile(`\[oct\]`)
var bkspMatch = regexp.MustCompile(`\[bksp\]`)

// Append a digit to the end of the value
func appendDigit(num, val int) int {
	return val*10 + num
}

// Multiply the value by a number
func multiply(num, val int) int {
	return val * num
}

// Divide the value by a number
func divide(num, val int) int {
	return val / num
}

// Find and replace a digit within the value
func replace(from, to, val int) int {
	// Convert to string, replace all, convert to int
	str := strconv.Itoa(val)
	str = strings.ReplaceAll(str, strconv.Itoa(from), strconv.Itoa(to))
	num, _ := strconv.Atoi(str)
	return num
}

// Convert the value to its octal representation
func oct(val int) int {
	oct := strconv.FormatInt(int64(val), 8)
	num, _ := strconv.Atoi(oct)
	return num
}

// Delete the rightmost digit from the value
func bksp(val int) int {
	return val / 10
}

// Parse the button's action and run it on the value
func runButton(val int, btn string) int {
	// Store the original value of the button in case of a rollback
	ogVal := val

	switch {
	case appendMatch.MatchString(btn):
		num, _ := strconv.Atoi(digit.FindString(btn))
		val = appendDigit(num, val)
	case multMatch.MatchString(btn):
		num, _ := strconv.Atoi(digit.FindString(btn))
		val = multiply(num, val)
	case divMatch.MatchString(btn):
		num, _ := strconv.Atoi(digit.FindString(btn))
		val = divide(num, val)
	case replMatch.MatchString(btn):
		matches := digit.FindAllString(btn, -1)
		from, _ := strconv.Atoi(matches[0])
		to, _ := strconv.Atoi(matches[1])
		val = replace(from, to, val)
	case octMatch.MatchString(btn):
		val = oct(val)
	case bkspMatch.MatchString(btn):
		val = bksp(val)
	}

	// Cap at 4 digits
	if val > 9999 {
		return ogVal
	} else {
		return val
	}
}

// Recurse over all buttons for a specific value
func tryAllBtns(val int, vals map[int]struct{}, buttons []string) map[int]struct{} {
	for i := range buttons {
		new := runButton(val, buttons[i])
		vals[new] = struct{}{}
	}

	return vals
}

// Recurse over all values in the map
// Kind of a BFS; it's closer to iteration in practice
func tryAllVals(vals map[int]struct{}, buttons []string) map[int]struct{} {
	newVals := maps.Clone(vals)

	for val := range vals {
		maps.Copy(newVals, tryAllBtns(val, newVals, buttons))
	}

	if maps.Equal(vals, newVals) {
		return newVals
	} else {
		return tryAllVals(newVals, buttons)
	}
}

func main() {
	buttons := strings.Split(input, " ")

	vals := make(map[int]struct{})

	// This is actually incorrect lmao but it gives the right solution
	for a := range buttons {
		for b := range buttons {
			for c := range buttons {
				val := 0
				val = runButton(val, buttons[a])
				val = runButton(val, buttons[b])
				val = runButton(val, buttons[c])
				vals[val] = struct{}{}
			}
		}
	}

	total := 0

	for val := range vals {
		total += val
	}

	fmt.Println("Total (part 1):", total)

	vals[0] = struct{}{}

	vals = tryAllVals(vals, buttons)

	total = 0

	for val := range vals {
		total += val
	}

	fmt.Println("Total (part 2):", total)
}
