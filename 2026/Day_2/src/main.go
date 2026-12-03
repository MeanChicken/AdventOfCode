package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

type ColorLink struct {
	letter   byte
	next     *ColorLink
	previous *ColorLink
}

func (c *ColorLink) getNext() *ColorLink {
	return c.next
}

func (c *ColorLink) getPrevious() *ColorLink {
	return c.previous
}

func connectChain() *ColorLink {
	red := ColorLink{letter: 'r', next: nil, previous: nil}
	orange := ColorLink{letter: 'o', next: nil, previous: nil}
	yellow := ColorLink{letter: 'y', next: nil, previous: nil}
	green := ColorLink{letter: 'g', next: nil, previous: nil}
	blue := ColorLink{letter: 'b', next: nil, previous: nil}
	violet := ColorLink{letter: 'v', next: nil, previous: nil}

	// Configure the linked list
	violet.next = &red
	violet.previous = &blue

	blue.next = &violet
	blue.previous = &green

	green.next = &blue
	green.previous = &yellow

	yellow.next = &green
	yellow.previous = &orange

	orange.next = &yellow
	orange.previous = &red

	red.next = &orange
	red.previous = &violet

	return &red
}

func main() {
	executeTaskOne := false

	if executeTaskOne {
		processList()
	} else {
		createMaxDistanceList()
	}
}

func processList() {
	file, err := os.Open("../task/input.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	reader := bufio.NewReader(file)

	distanceTraveled := 0

	list := connectChain()

	for {
		letter, err := reader.ReadByte()

		if err == io.EOF {
			break
		}

		if err != nil {
			panic(err)
		}

		for {
			if list.letter == letter {
				break
			}

			distanceTraveled++
			list = list.getNext()
		}

		fmt.Printf("%c\n", letter)
	}

	fmt.Printf("Distance: %d", distanceTraveled)

}

func createMaxDistanceList() {
	file, err := os.Open("../task/input.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	reader := bufio.NewReader(file)

	distanceTraveled := 0
	list := connectChain()

	colors := map[byte]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}

	// Get color count
	for {
		letter, err := reader.ReadByte()

		if err == io.EOF {
			break
		}

		if err != nil {
			panic(err)
		}

		if _, exists := colors[letter]; exists {
			colors[letter]++
		}
	}

	potentialDistance := 6
	for {
		if colors[list.letter] > 0 {
			// This instruction is available
			colors[list.letter]--
			distanceTraveled += potentialDistance
			potentialDistance = 6
		} else {
			list = list.getPrevious()
			potentialDistance--
		}

		if potentialDistance == 0 {
			break
		}
	}

	fmt.Printf("Max Distance: %d", distanceTraveled)
}
