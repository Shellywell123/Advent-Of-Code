package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func Parse(filename string) []int {
	file, _ := os.Open(filename)
	fscanner := bufio.NewScanner(file)

	IDs := []int{}

	for fscanner.Scan() {
		line := fscanner.Text()
		n, _ := strconv.Atoi(string(line))
		IDs = append(IDs, n)
	}

	return IDs
}

func Part1(filename string) int {
	IDs := Parse(filename)

	// use map to count
	counts := make(map[int]int)
	for _, id := range IDs {
		counts[id] += 1
	}

	// find the max 3 times
	maxCount := []int{0, 0}
	maxCounts := map[int]int{}

	for len(maxCounts) < 3 {
		for i, c := range counts {
			if c >= maxCount[1] {
				maxCount[0] = i
				maxCount[1] = c
			}
		}
		maxCounts[maxCount[0]] = counts[maxCount[0]]
		delete(counts, maxCount[0])
		maxCount = []int{0, 0}
	}

	ans := 1
	for id, _ := range maxCounts {
		ans *= id
	}

	return ans
}

func Part2(filename string) int {
	IDs := Parse(filename)

	// use map to count
	counts := make(map[int]int)
	for _, id := range IDs {
		counts[id] += 1
	}

	// find the min 3 times
	minCount := []int{1000, 10000}
	minCounts := map[int]int{}

	for len(minCounts) < 3 {
		for i, c := range counts {
			if c <= minCount[1] {
				minCount[0] = i
				minCount[1] = c
			}
		}
		minCounts[minCount[0]] = counts[minCount[0]]
		delete(counts, minCount[0])
		minCount = []int{1000, 10000}
	}

	ans := 1
	for id, _ := range minCounts {
		ans *= id
	}

	return ans
}

func main() {
	fmt.Println("Advent-Of-Code 2026 - Day01")
	fmt.Printf("Tests : Answer to Part 1 = %v\n", Part1("tests.txt"))
	fmt.Printf("Inputs: Answer to Part 1 = %v\n", Part1("inputs.txt"))
	fmt.Printf("Tests : Answer to Part 2 = %v\n", Part2("tests.txt"))
	fmt.Printf("Inputs: Answer to Part 2 = %v\n", Part2("inputs.txt"))
}
