package main

import (
	"cmp"
	"fmt"
	"log"
	"slices"

	"github.com/kevin-kho/aoc-utilities/common"
)

type Id struct {
	Val   int
	Count int
}

func SolvePartOne(intArr []int) int {

	mp := make(map[int]int)
	for _, val := range intArr {
		mp[val]++
	}

	var ids []Id
	for val, ct := range mp {
		ids = append(ids, Id{Val: val, Count: ct})
	}

	slices.SortFunc(ids, func(a, b Id) int {
		return cmp.Compare(b.Count, a.Count)
	})

	return ids[0].Val * ids[1].Val * ids[2].Val

}

func SolvePartTwo(intArr []int) int {
	mp := make(map[int]int)
	for _, val := range intArr {
		mp[val]++
	}

	var ids []Id
	for val, ct := range mp {
		ids = append(ids, Id{Val: val, Count: ct})
	}

	slices.SortFunc(ids, func(a, b Id) int {
		return cmp.Compare(a.Count, b.Count)
	})

	return ids[0].Val * ids[1].Val * ids[2].Val
}

func main() {
	data, err := common.ReadInput("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	data = common.TrimNewLineSuffix(data)

	intArr, err := common.ParseIntArray(data, []byte{'\n'})
	if err != nil {
		log.Fatal(err)
	}

	resPartOne := SolvePartOne(intArr)
	fmt.Println(resPartOne)

	resPartTwo := SolvePartTwo(intArr)
	fmt.Println(resPartTwo)

}
