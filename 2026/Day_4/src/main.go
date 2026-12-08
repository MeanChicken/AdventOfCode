package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// If solution should run as task one
	runAsTaskOne := false

	file, err := os.Open("../task/input.txt")
	if err != nil {
		panic(err)
	}

	defer file.Close()
	scanner := bufio.NewScanner(file)

	instructionsCount := 0

	if runAsTaskOne {
		for scanner.Scan() {
			line := scanner.Text()
			something(line, &instructionsCount)
		}
	} else {
		var combinedLine strings.Builder
		for scanner.Scan() {
			line := scanner.Text()
			combinedLine.WriteString(line)
		}
		something(combinedLine.String(), &instructionsCount)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Printf("Total instructions: %d", instructionsCount)
}

func something(line string, instructionsCount *int) {
	for i := 1; i <= len(line); i++ {
		result := isValidInstructionLenght(line, i)
		if result {
			*instructionsCount += i
			fmt.Printf("Solved %s in %d instructions\n", line, i)
			return
		} else {
			fmt.Printf("Wrong %s\n", line)
		}
	}
}

func isValidInstructionLenght(line string, lenght int) bool {
	instructions := make([]byte, lenght)

	for i := 0; i < len(line); i++ {
		color := line[i]

		if color == '?' {
			continue
		}

		index := i % lenght

		if instructions[index] == 0 {
			instructions[index] = color
			continue
		} else if instructions[index] != color {
			return false
		}
	}
	return true
}
