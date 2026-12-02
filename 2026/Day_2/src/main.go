package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

type ColorLink struct {
	letter byte
	next   *ColorLink
}

func (c *ColorLink) getNext() *ColorLink {
	return c.next
}

func connectChain() *ColorLink {
	violet := ColorLink{letter: 'v', next: nil}
	blue := ColorLink{letter: 'b', next: &violet}
	green := ColorLink{letter: 'g', next: &blue}
	yellow := ColorLink{letter: 'y', next: &green}
	orange := ColorLink{letter: 'o', next: &yellow}
	red := ColorLink{letter: 'r', next: &orange}

	violet.next = &red

	return &red
}

func main() {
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

		if list.letter == letter {
			// No point moving as its a full circle
			distanceTraveled += 6
			continue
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
