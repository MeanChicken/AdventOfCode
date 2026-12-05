package main

import (
	"bufio"
	"fmt"
	"os"
)

type Tree struct {
	x int
	y int
}

func main() {
	file, err := os.Open("../task/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	trees := []Tree{}
	treeMap := map[Tree]bool{}

	scanner := bufio.NewScanner(file)
	x := 0

	// Parse forest
	for scanner.Scan() {
		for y, letter := range scanner.Text() {
			if letter == '#' {
				tree := Tree{x: x, y: y}
				trees = append(trees, tree)
				treeMap[tree] = true
			}
		}
		x++
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// Count squares
	squareCounter := 0

	for _, a := range trees {
		for _, b := range trees {
			// Find two trees along the X axis
			if a.y != b.y || b.x <= a.x {
				continue
			}

			// Calculate side length
			distance := b.x - a.x

			// Calculate remaining corners
			c := Tree{x: a.x, y: a.y + distance}
			d := Tree{x: b.x, y: b.y + distance}

			// Verify that both corners exist
			if treeMap[c] && treeMap[d] {
				squareCounter++
			}
		}
	}

	fmt.Println("Squares:", squareCounter)
}
