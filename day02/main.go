package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/kevin-kho/aoc-utilities/common"
)

func Move(program string) int {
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

func SolvePartOne(program string) int {
	return Move(program)
}

func SolvePartTwo(program string) int {
	program = RearrangeProgram(program)
	return Move(program)
}

func RearrangeProgram(program string) string {
	// If waypoints is "roygbv" repeating, and we know we start with "r"
	// We should rearrange it so it's greedily selecting the furthest waypoint
	// So it should look like: rvbgyo
	mp := make(map[rune]int)
	for _, r := range program {
		mp[r]++
	}

	var sb strings.Builder

	for _, r := range "rvbgyo" {

		for range mp[r] {
			sb.WriteRune(r)
		}

	}

	return sb.String()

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

	resPartTwo := SolvePartTwo(program)
	fmt.Println(resPartTwo)

}
