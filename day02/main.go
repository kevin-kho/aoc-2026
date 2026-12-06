package main

import (
	"fmt"
	"log"

	"github.com/kevin-kho/aoc-utilities/common"
)

func SolvePartOne(program string) int {
	waypoints := "roygbv"
	N := len(waypoints)
	i := 0

	var res int

	for _, pVal := range program {

		i++
		iMod := i % N
		steps := 1

		for pVal != rune(waypoints[iMod]) {
			i++
			iMod = i % N
			steps++
		}

		res += steps

	}

	return res

}

func main() {
	// data, err := common.ReadInput("inputExample.txt")
	data, err := common.ReadInput("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	data = common.TrimNewLineSuffix(data)

	program := string(data)

	resPartOne := SolvePartOne(program)
	fmt.Println(resPartOne)

}
