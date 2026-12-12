package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/kevin-kho/aoc-utilities/common"
)

type Grid [][]byte

func (g Grid) IsTree(x, y int) bool {
	Y := len(g)
	X := len(g[0])

	// Check for out of bounds
	if !(0 <= x && x < X) || !(0 <= y && y < Y) {
		return false
	}

	if g[y][x] != '#' {
		return false
	}

	return true

}

func CreateGrid(data []byte) Grid {
	return bytes.Split(data, []byte{'\n'})
}

func SolvePartOne(grid Grid) int {

	var res int

	Y := len(grid)
	X := len(grid[0])

	for x1 := range X {
		for y1 := range Y {

			// Case: not tree
			if !grid.IsTree(x1, y1) {
				continue
			}

			// Case: at the edge
			if x1 == X-1 || y1 == Y-1 {
				continue
			}

			// Find bottom right & check
			x2 := x1 + 1
			y2 := y1 + 1
			for x2 < X && y2 < Y {
				if grid.IsTree(x2, y2) && grid.IsTree(x1, y2) && grid.IsTree(x2, y1) {
					res++
				}
				x2++
				y2++
			}

		}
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

	grid := CreateGrid(data)

	resPartOne := SolvePartOne(grid)
	fmt.Println(resPartOne)

}
