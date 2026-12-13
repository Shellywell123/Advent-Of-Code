package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type button struct {
	// int = insert
	// * = multiply
	// / = divide
	// > replace
	// < bkspc
	// 8 octal
	Operation string
	Magnitude int
	Target    int
}

func Parse(filename string) []button {
	file, _ := os.Open(filename)
	fscanner := bufio.NewScanner(file)

	buttons := []button{}

	for fscanner.Scan() {
		line := fscanner.Text()
		buttonsStrings := strings.Split(line, " ")
		for _, buttonString := range buttonsStrings {
			strippedButtonString := buttonString[1 : len(buttonString)-1]

			if strippedButtonString[0] == '*' {
				buttonMagnitude, _ := strconv.Atoi(strippedButtonString[1:])
				buttons = append(buttons, button{"*", buttonMagnitude, 0})
			} else if strippedButtonString[0] == '/' {
				buttonMagnitude, _ := strconv.Atoi(strippedButtonString[1:])
				buttons = append(buttons, button{"/", buttonMagnitude, 0})
			} else if strings.Contains(strippedButtonString, "oct") {
				buttons = append(buttons, button{"8", 0, 0})
			} else if strings.Contains(strippedButtonString, "->") {
				madTar := strings.Split(strippedButtonString, "->")
				mag, _ := strconv.Atoi(madTar[0])
				tar, _ := strconv.Atoi(madTar[1])
				buttons = append(buttons, button{">", tar, mag})
			} else if strings.Contains(strippedButtonString, "bksp") {
				buttons = append(buttons, button{"<", 0, 0})
			} else {
				buttonMagnitude, _ := strconv.Atoi(strippedButtonString)
				buttons = append(buttons, button{"ins", buttonMagnitude, 0})
			}
		}

	}

	return buttons
}

func replace(num int, Target int, mag int) int {
	numString := strconv.Itoa(num)
	numString = strings.ReplaceAll(numString, strconv.Itoa(Target), strconv.Itoa(mag))
	result, _ := strconv.Atoi(numString)
	return result
}

func multiply(num int, mag int) int {
	return num * mag
}

func divide(num int, mag int) int {
	return num / mag // will this need float?
}

func octal(num int) int {
	octalStr := strconv.FormatInt(int64(num), 8)
	octal, _ := strconv.Atoi(octalStr)
	return octal
}

func apnd(num int, mag int) int {
	stringNum := strconv.Itoa(num)
	stringMag := strconv.Itoa(mag)
	result, _ := strconv.Atoi(stringNum + stringMag)
	return result
}

func bkspc(num int) int {
	stringNum := strconv.Itoa(num)
	result, _ := strconv.Atoi(stringNum[:len(stringNum)-1])
	return result
}

func PressAllButtons(fourDigitLimit bool, foundAnswersList []int, foundAnswersMap map[int][]button, digitLimit int, currentValue int, combination []button, buttons []button, maxPresses int, debug bool) (map[int][]button, []int) {
	combinationTrial := []button{}
	for _, btn := range buttons {

		// apply the button

		currentValueTrial := 0
		switch btn.Operation {
		case "ins":
			currentValueTrial = apnd(currentValue, btn.Magnitude)
		case "<":
			currentValueTrial = bkspc(currentValue)
		case "8":
			currentValueTrial = octal(currentValue)
		case "*":
			currentValueTrial = multiply(currentValue, btn.Magnitude)
		case ">":
			currentValueTrial = replace(currentValue, btn.Target, btn.Magnitude)
		case "/":
			currentValueTrial = divide(currentValue, btn.Magnitude)
		}

		combinationTrial = []button{}
		combinationTrial = append(combinationTrial, combination...)
		combinationTrial = append(combinationTrial, btn)

		// skip if answer outside limits
		if 0 > currentValueTrial || currentValueTrial > digitLimit {
			continue
		}

		// skip if answer already found
		_, alreadyCached := foundAnswersMap[currentValueTrial]
		if alreadyCached {
			continue
		}

		// save new found answers
		foundAnswersMap[currentValueTrial] = combinationTrial
		foundAnswersList = append(foundAnswersList, currentValueTrial)
	}

	return foundAnswersMap, foundAnswersList
}

func Solve(foundAnswersMap map[int][]button, buttons []button, maxButtonPresses int, digitLimit int, fourDigitLimit bool, debug bool) int {

	// press all buttons on every found value in a loop
	foundAnswersList := []int{0}

	for i := 0; i < len(foundAnswersList); i++ {

		currentFoundValue := foundAnswersList[i]
		currentCombination := foundAnswersMap[currentFoundValue]

		// enforce max button presses
		if len(currentCombination) >= maxButtonPresses {
			continue
		}

		foundAnswersMap, foundAnswersList = PressAllButtons(fourDigitLimit, foundAnswersList, foundAnswersMap, digitLimit, currentFoundValue, currentCombination, buttons, maxButtonPresses, debug)

	}

	if debug {
		for k, v := range foundAnswersMap {
			fmt.Println(k, v)
		}

	}
	total := 0
	for k, _ := range foundAnswersMap {
		total += k
	}

	return total
}

func Part1(filename string, debug bool) int {
	buttons := Parse(filename)

	foundAnswersMap := map[int][]button{}
	ans := Solve(foundAnswersMap, buttons, 3, 999, false, debug)

	return ans
}

func Part2(filename string, debug bool) int {
	buttons := Parse(filename)

	foundAnswersMap := map[int][]button{}
	if len(foundAnswersMap) == 0 {
		foundAnswersMap = map[int][]button{}
	}

	ans := Solve(foundAnswersMap, buttons, 1000, 9999, true, debug)

	return ans
}

func main() {
	fmt.Println("Advent-Of-Code 2026 - Day05")
	fmt.Printf("Tests : Answer to Part 1 = %v\n", Part1("tests.txt", false))
	fmt.Printf("Inputs: Answer to Part 1 = %v\n", Part1("inputs.txt", false))
	fmt.Printf("Tests : Answer to Part 2 = %v\n", Part2("tests.txt", false))
	fmt.Printf("Inputs: Answer to Part 2 = %v\n", Part2("inputs.txt", false))
}
