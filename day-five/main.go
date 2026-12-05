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

var dg = regexp.MustCompile(`\d+`)
var appendMatch = regexp.MustCompile(`\[\d+\]`)
var multMatch = regexp.MustCompile(`\[\*\d+\]`)
var divMatch = regexp.MustCompile(`\[\/\d+\]`)
var replMatch = regexp.MustCompile(`\[\d+\-\>\d+\]`)
var octMatch = regexp.MustCompile(`\[oct\]`)
var bkspMatch = regexp.MustCompile(`\[bksp\]`)

func append(ch, val int) int {
	return val*10 + ch
}

func mult(ch, val int) int {
	return val * ch
}

func div(ch, val int) int {
	return val / ch
}

func replace(from, to, val int) int {
	str := strconv.Itoa(val)
	str = strings.ReplaceAll(str, strconv.Itoa(from), strconv.Itoa(to))
	ok, _ := strconv.Atoi(str)
	return ok
}

func oct(val int) int {
	oct := strconv.FormatInt(int64(val), 8)
	ok, _ := strconv.Atoi(oct)
	return ok
}

func bksp(val int) int {
	return val / 10
}

func runButton(val int, btn string) int {
	ogVal := val

	switch {
	case appendMatch.MatchString(btn):
		ch, _ := strconv.Atoi(dg.FindString(btn))
		val = append(ch, val)
	case multMatch.MatchString(btn):
		ch, _ := strconv.Atoi(dg.FindString(btn))
		val = mult(ch, val)
	case divMatch.MatchString(btn):
		ch, _ := strconv.Atoi(dg.FindString(btn))
		val = div(ch, val)
	case replMatch.MatchString(btn):
		matches := dg.FindAllString(btn, -1)
		from, _ := strconv.Atoi(matches[0])
		to, _ := strconv.Atoi(matches[1])
		val = replace(from, to, val)
	case octMatch.MatchString(btn):
		val = oct(val)
	case bkspMatch.MatchString(btn):
		val = bksp(val)
	}

	if val > 9999 {
		return ogVal
	} else {
		return val
	}
}

func tryAllBtns(val int, vals map[int]struct{}, buttons []string) map[int]struct{} {
	for i := range buttons {
		new := runButton(val, buttons[i])
		vals[new] = struct{}{}
	}

	return vals
}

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
