package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Parse(filename string) string{
	file, _ := os.Open(filename)
	fscanner := bufio.NewScanner(file)

	input := ""

	for fscanner.Scan() {
		input = fscanner.Text()
	}

	return input
}


func Part1(filename string) int {
	input := Parse(filename)

	// generate the path of colors
	path:= strings.Repeat("roygbv", 100000)
	colorPositions := map[string][]int{}
	for i, c := range path {
		colorPositions[string(c)] = append(colorPositions[string(c)], i)
	}

	ans := 0
	for _, c := range input {
		for _, pos := range colorPositions[string(c)] {
			if pos > ans {
				ans = pos
				break
			}
		}
	}

	return ans
}

func Part2(filename string, debug bool) int {
	input := Parse(filename)

	inputOptions := map[string]int{}
	for _, c := range input {
		inputOptions[string(c)] += 1
	}

	// generate the path of colors
	path:= strings.Repeat("roygbv", 100000)
	colorPositions := map[string][]int{}
	for i, c := range path {
		colorPositions[string(c)] = append(colorPositions[string(c)], i)
	}

	bestPath := []string{}
	currentPos := 0
	for i := 0; i <  len(input); i++ {

		nextHigestPos := 0 
		nextHigestPosOption := ""
		nextPossibleOptions := map[string]int{}

		// find the next position of each available option in the input options
		for option, optionAmount := range inputOptions {

			// skip if the option amount is 0
			if optionAmount == 0 {
				continue
			}

			// find the next highest position in the path
			for _, nextPossiblePosition := range colorPositions[string(option)] {
				if nextPossiblePosition > currentPos && nextPossiblePosition >= nextHigestPos {
					nextPossibleOptions[option] = nextPossiblePosition
					break
				}
			}
		}
		if debug {
			fmt.Println("Next Possible Options: ", nextPossibleOptions)
		}

		// select the next highest position from the next possible options
		for option, nextPossiblePosition := range nextPossibleOptions {
			if nextPossiblePosition >= nextHigestPos {
				nextHigestPos = nextPossiblePosition
				nextHigestPosOption = option
			}
		}
		
		if debug {
			fmt.Println("Next Highest Position: ", nextHigestPos)
			fmt.Println("Next Highest Position Option: ", nextHigestPosOption)
		}

		// update the current position and the input options
		currentPos = nextHigestPos
		inputOptions[nextHigestPosOption] -= 1
		bestPath = append(bestPath, nextHigestPosOption)
		if debug {
			fmt.Println("Best Path: ", bestPath)
		}
			
	}

	if debug {
		fmt.Println("Best Path: ", bestPath)
		fmt.Println("Current Position: ", currentPos)
	}

	ans := currentPos

	return ans
}
func main() {
	fmt.Println("Advent-Of-Code 2026 - Day02")
	fmt.Printf("Tests : Answer to Part 1 = %v\n", Part1("tests.txt"))
	fmt.Printf("Inputs: Answer to Part 1 = %v\n", Part1("inputs.txt"))
	fmt.Printf("Tests : Answer to Part 2 = %v\n", Part2("tests.txt", false))
	fmt.Printf("Inputs: Answer to Part 2 = %v\n", Part2("inputs.txt", false))
}
