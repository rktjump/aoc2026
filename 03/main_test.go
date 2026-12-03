package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSquares(t *testing.T) {

	testCases := []struct {
		data            []string
		expectedSquares int
	}{
		{[]string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		}, 1},
		{[]string{
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		}, 1},
		{[]string{
			".....",
			".....",
			".##..",
			".##..",
			".....",
		}, 1},
		{[]string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, 1},
		{[]string{
			"#..#",
			".##.",
			".##.",
			"#..#",
		}, 2},
		{[]string{
			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		}, 2},
		{[]string{
			"#...#..",
			".......",
			"..#...#",
			".......",
			"#...#..",
			".......",
			"..#...#",
		}, 2},
		{[]string{
			".##..",
			".##.#",
			".....",
			"#.##.",
			"..##.",
		}, 2},
		{[]string{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		}, 5},
		{[]string{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		}, 30},
	}

	for i, tt := range testCases {
		t.Run(fmt.Sprintf("test %d", i), func(t *testing.T) {
			fmap := NewForestMap(tt.data)
			assert.Equal(t, tt.expectedSquares, countSquares(fmap))
		})
	}
}

func TestSquaresWithRotations(t *testing.T) {
	testCases := []struct {
		data            []string
		expectedSquares int
	}{
		{[]string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#"}, 1},
		{[]string{
			".#...",
			"....#",
			".....",
			"#....",
			"...#."}, 1},
		{[]string{
			"..#..",
			".....",
			"#...#",
			".....",
			"..#.."}, 1},
		{[]string{
			"....#..",
			".......",
			"#......",
			".......",
			"......#",
			".......",
			"..#...."}, 1},
		{[]string{
			"#..#..#",
			".......",
			".......",
			"#..#..#",
			".......",
			".......",
			"#..#..#"}, 6},
		{[]string{
			"..#....",
			"....#..",
			".#....#",
			"...#...",
			"#....#.",
			"..#....",
			"....#.."}, 6},
		{[]string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, 5},
		{[]string{
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
		}, 196},
	}
	for i, tt := range testCases {
		t.Run(fmt.Sprintf("test %d", i), func(t *testing.T) {
			fmap := NewForestMap(tt.data)
			assert.Equal(t, tt.expectedSquares, countRotatedSquares(fmap))
		})
	}

}

func TestMakeCoords(t *testing.T) {
	tests := []struct {
		x    int
		y    int
		dx   int
		dy   int
		want []point
	}{
		{3, 0, 1, 3, []point{{3, 0}, {4, 3}, {1, 4}, {0, 1}}},
		{1, 0, 1, 1, []point{{1, 0}, {2, 1}, {1, 2}, {0, 1}}},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("test %d", i), func(t *testing.T) {
			assert.Equal(t, tt.want, makeRotatedSquareCoords(tt.x, tt.y, tt.dx, tt.dy))
		})
	}
}
