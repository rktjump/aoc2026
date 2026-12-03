package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	TREE   = '#'
	GROUND = '.'
)

type point struct{ x, y int }

func between(lower, upper, n int) bool {
	return n >= lower && n <= upper
}

func inRange(width, height int, p point) bool {
	return between(0, width, p.x) && between(0, height, p.y)
}

type ForestMap [][]rune

func (fm ForestMap) height() int { return len(fm) }

func (fm ForestMap) width() int { return len(fm[0]) }

func NewForestMap(data []string) ForestMap {
	ret := make(ForestMap, len(data))
	for n, line := range data {
		ret[n] = []rune(line)
	}
	return ret
}

func allTrees(fm ForestMap, coords []point) bool {
	for _, c := range coords {
		if fm[c.y][c.x] != TREE {
			return false
		}
	}
	return true
}

func isSquare(fm ForestMap, x1, y1, x2, y2 int) bool {
	return allTrees(fm, []point{
		{x1, y1}, {x1, y2}, {x2, y1}, {x2, y2}})
}

func countSquaresFrom(fm ForestMap, x, y int) int {
	count := 0
	steps := min(fm.width()-x-1, fm.height()-y-1)

	for s := 1; s <= steps; s++ {
		if isSquare(fm, x, y, x+s, y+s) {
			count += 1
		}
	}
	return count
}

func countSquares(fm ForestMap) int {
	count := 0
	for y := range fm.width() - 1 {
		for x := range fm.height() - 1 {
			if fm[y][x] == TREE {
				count += countSquaresFrom(fm, x, y)
			}
		}
	}
	return count
}

func allInRange(fm ForestMap, coords []point) bool {
	for _, c := range coords {
		if !inRange(fm.width()-1, fm.height()-1, c) {
			return false
		}
	}
	return true
}

func makeRotatedSquareCoords(x int, y int, dx int, dy int) []point {
	/*
			01234
		0	...#.
		1	#....
		2	.....
		3	....#
		4	.#...

		3,0+1+3 => {
			{3,0} // start
			{4,3} // x + dx,	 			y + dy
			{1,4} // x + dx - dy,  		 	y + dy + dx
			{0,1} // x + dx - dy - dx, 		y + dy + dx - dy
				  // x - dy,				y + dx
		}
	*/
	coords := []point{
		{x, y},
		{x + dx, y + dy},
		{x + dx - dy, y + dy + dx},
		{x - dy, y + dx},
	}
	return coords
}

func isRotatedSquare(fm ForestMap, x, y, dx, dy int) bool {
	coords := makeRotatedSquareCoords(x, y, dx, dy)
	if !allInRange(fm, coords) {
		return false
	}
	return allTrees(fm, coords)
}

func countRotatedSquaresFrom(fm ForestMap, x, y int) int {
	count := 0
	// inefficient
	steps := max(fm.width(), fm.height())
	for dx := 1; dx <= steps; dx++ {
		for dy := 1; dy <= steps; dy++ {
			if isRotatedSquare(fm, x, y, dx, dy) {
				count++
			}
		}
	}
	return count
}

func countRotatedSquares(fm ForestMap) int {
	count := countSquares(fm)
	for y := range fm.width() - 1 {
		for x := range fm.height() - 1 {
			if fm[y][x] == TREE {
				count += countRotatedSquaresFrom(fm, x, y)
			}
		}
	}
	return count
}

func readMapFromFile(file string) ForestMap {
	f, err := os.Open(file)
	if err != nil {
		panic("open")
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
		if err := sc.Err(); err != nil {
			panic(err)
		}
	}
	return NewForestMap(lines)
}

func main() {
	forestMap := readMapFromFile("input.txt")
	// part 1
	// squares := countSquares(forestMap)
	// part 2
	squares := countRotatedSquares(forestMap)
	fmt.Println(squares)
}
