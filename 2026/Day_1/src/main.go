package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	file, err := os.Open("../task/input.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	idMap := map[int]int{}

	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}

		idMap[id]++
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	idsMax := slices.Collect(maps.Keys(idMap))
	idsMin := slices.Collect(maps.Keys(idMap))

	slices.SortFunc(idsMax, func(a, b int) int {
		return idMap[b] - idMap[a]
	})

	slices.SortFunc(idsMin, func(a, b int) int {
		return idMap[a] - idMap[b]
	})

	resultMax := idsMax[0] * idsMax[1] * idsMax[2]
	resultMin := idsMin[0] * idsMin[1] * idsMin[2]

	fmt.Printf("Min: %d * %d * %d = %d\n",
		idsMin[0], idsMin[1], idsMin[2], resultMin)

	fmt.Printf("Max: %d * %d * %d = %d\n",
		idsMax[0], idsMax[1], idsMax[2], resultMax)
}
