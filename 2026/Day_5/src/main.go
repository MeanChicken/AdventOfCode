package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type FancyMicrowave struct {
	value int
}

func (fm *FancyMicrowave) safeGuard(value int) int {
	if value > 9999 {
		return fm.value
	}

	return value
}

func (fm *FancyMicrowave) appendValue(A int) {
	result, err := strconv.Atoi(strconv.Itoa(fm.value) + strconv.Itoa(A))
	if err != nil {
		panic(err)
	}

	fm.value = fm.safeGuard(result)
}

func (fm *FancyMicrowave) multiply(A int) {
	fm.value = fm.safeGuard(fm.value * A)
}

func (fm *FancyMicrowave) divide(A int) {
	// Prevent division with 0
	if fm.value == 0 || A == 0 {
		fm.value = 0
		return
	}

	fm.value = fm.safeGuard(fm.value / A)
}

func (fm *FancyMicrowave) replaceAll(A int, B int) {
	valueStr := strconv.Itoa(fm.value)
	aStr := strconv.Itoa(A)
	bStr := strconv.Itoa(B)
	replacedStr := strings.ReplaceAll(valueStr, aStr, bStr)

	result, err := strconv.Atoi(replacedStr)
	if err != nil {
		panic(err)
	}

	fm.value = fm.safeGuard(result)
}

func (fm *FancyMicrowave) octal() {
	result, err := strconv.Atoi(
		strconv.FormatInt(int64(fm.value), 8),
	)
	if err != nil {
		panic(err)
	}

	fm.value = fm.safeGuard(result)
}

func (fm *FancyMicrowave) shiftPop() {
	fm.value = fm.safeGuard(fm.value / 10)
}

func (fm *FancyMicrowave) pressButton(button string) {
	// Remove brackets
	button = button[1 : len(button)-1]

	operation := fm.identifyButtonOperation(button)

	switch operation {
	case 0:
		a := fm.extractButtonValue(button)
		fm.appendValue(a)

	case 1:
		a := fm.extractButtonValue(button[1:])
		fm.multiply(a)

	case 2:
		a := fm.extractButtonValue(button[1:])
		fm.divide(a)

	case 3:
		parts := strings.Split(button, "->")
		a := fm.extractButtonValue(parts[0])
		b := fm.extractButtonValue(parts[1])
		fm.replaceAll(a, b)

	case 4:
		fm.octal()

	case 5:
		fm.shiftPop()
	}
}

func (fm *FancyMicrowave) identifyButtonOperation(button string) int {
	if strings.Contains(button, "*") {
		return 1
	} else if strings.Contains(button, "/") {
		return 2
	} else if strings.Contains(button, "->") {
		return 3
	} else if button == "oct" {
		return 4
	} else if button == "bksp" {
		return 5
	}

	return 0
}

func (fm *FancyMicrowave) extractButtonValue(value string) int {
	result, err := strconv.Atoi(value)
	if err != nil {
		panic(err)
	}

	return result
}

func (fm *FancyMicrowave) reset() {
	fm.value = 0
}

func (fm *FancyMicrowave) Dvelve(
	buttons []string,
	uniqueValues map[int]int,
) {
	if _, exists := uniqueValues[fm.value]; exists {
		return
	}

	uniqueValues[fm.value] = fm.value

	for _, button := range buttons {
		next := *fm
		next.pressButton(button)

		next.Dvelve(buttons, uniqueValues)
	}
}

func main() {
	file, err := os.Open("../task/input.txt")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	scanner.Scan()
	line := scanner.Text()

	fm := FancyMicrowave{}

	buttons := strings.Split(line, " ")

	uniqueValues := map[int]int{}

	fmt.Printf("%s", buttons)
	fm.Dvelve(buttons, func (fm *FancyMicrowave) Dvelve(
    buttons []string,
    uniqueValues map[int]int,
) {
    if _, exists := uniqueValues[fm.value]; exists {
        return
    }

    uniqueValues[fm.value] = fm.value

    for _, button := range buttons {
        next := *fm
        next.pressButton(button)

        next.Dvelve(buttons, uniqueValues)
    }
}uniqueValues)

	sum := 0
	for _, value := range uniqueValues {
		sum += value
	}

	fmt.Printf("*Pling*\n %d\n", sum)

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
