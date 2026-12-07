package main

import (
	"bufio"
	"fmt"
	"os"
)

func Parse(filename string) []string {
	file, _ := os.Open(filename)
	fscanner := bufio.NewScanner(file)

	barcodes := []string{}
	for fscanner.Scan() {
		barcode := fscanner.Text()
		barcodes = append(barcodes, barcode)
	}

	return barcodes
}

func Parse2(filename string) string {
	file, _ := os.Open(filename)
	fscanner := bufio.NewScanner(file)

	barcode := ""
	for fscanner.Scan() {
		barcode += fscanner.Text()
	}

	return barcode
}

// if we are trying a 7 digit instruction
// find possible digit 1
// rxxxxxxx
// then poosible digit 2
// rvxxxxxx
// etc
func tryNextNInstruction(barcode string, N int, debug bool) ([]rune, bool) {

	colors := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	instructions := []rune{}
	for u := 0; u < N; u++ {
		instructions = append(instructions, 'x')
	}

	solvedAllDigits := 0
	n := 0
	for n < N {
		for _, c := range colors {
			instructionsTrial := []rune{}
			instructionsTrial = append(instructionsTrial, instructions...)
			instructionsTrial[n] = c

			if debug {
				fmt.Print(N, " testing ",)
				for _, i := range instructionsTrial {
					fmt.Printf("%c", i)
				}
				fmt.Println(" against", barcode)
			}

			solvedDigit := true
			for i := 0; i < len(barcode)-n; i += N {

				if barcode[i+n] != byte(c) && barcode[i+n] != '?' {
					solvedDigit = false
					break
				}
			}
			
			if solvedDigit {
				instructions[n] = c
				solvedAllDigits++
				break
			}
		}
		n++
		
	}
	if solvedAllDigits == N {
		return instructions, true
	}
	return instructions, false

}


func Part1(filename string, debug bool) int {
	barcodes := Parse(filename)

	ans := 0

	for _, barcode := range barcodes {

		n := 1
		N := 100

		for n <= N {
			instructions, solved := tryNextNInstruction(barcode, n, debug)

			if solved {
				if debug {
					fmt.Print("\n", barcode, " solved with ", n, " ", )
					for _, i := range instructions {
						fmt.Printf("%c", i)
					}
				}
				ans += n
				break
			}
			n++
		}
	}

	return ans
}


func Part2(filename string, debug bool) int {
	barcode := Parse2(filename)

	ans := 0

	n := 1
	N := 25000

	for n <= N {

		_, solved := tryNextNInstruction(barcode, n, debug)

		if solved {
			if debug {
				fmt.Println(barcode, " solved with ", n)
			}
			ans = n
			break
		}
		n++
	}

	return ans
}

func main() {
	fmt.Println("Advent-Of-Code 2026 - Day04")
	fmt.Printf("Tests : Answer to Part 1 = %v\n", Part1("tests.txt", false))
	fmt.Printf("Inputs: Answer to Part 1 = %v\n", Part1("inputs.txt", false))
	fmt.Printf("Tests : Answer to Part 2 = %v\n", Part2("tests.txt", false))
	fmt.Printf("Inputs: Answer to Part 2 = %v\n", Part2("inputs.txt", false))
}
