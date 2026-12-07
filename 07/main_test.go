package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var INSTRUCTIONS = []string{
	"A is at 10606,13707",
	"B is +17,-161 from A",
	"C is -91,+60 from D",
	"E is at 10379,13888",
	"G is +0,-0 from H",
	"SHOVEL is between F and C",
	"F is at 9960,13817",
	"D is between E and B",
}

func TestEvaluation(t *testing.T) {
	st := SymbolTable{
		"A": Value{Point{3, 4}},
		"B": From{From: Symbol{Name: "A"}, Delta: Point{1, 1}},
		"C": From{From: Symbol{Name: "B"}, Delta: Point{1, 1}},
		"D": Between{First: Symbol{"A"}, Second: Value{Point{3, 8}}},
	}
	assert.Equal(t, Point{3, 4}, st["A"].Evaluate(st).p)
	assert.Equal(t, Point{4, 5}, st["B"].Evaluate(st).p)
	assert.Equal(t, Point{5, 6}, st["C"].Evaluate(st).p)
	assert.Equal(t, Point{3, 6}, st["D"].Evaluate(st).p)

}

func TestExpressions(t *testing.T) {
	st := SymbolTable{
		// A is at 10606,13707
		"A": Value{Point{10606, 13707}},
		// B is +17,-161 from A
		"B": From{From: Symbol{Name: "A"}, Delta: Point{+17, -161}},
		// C is -91,+60 from D
		"C": From{From: Symbol{Name: "D"}, Delta: Point{-91, +60}},
		// E is at 10379,13888
		"E": Value{Point{10379, 13888}},
		// G is +0,-0 from H
		"G": From{From: Symbol{Name: "H"}, Delta: Point{+0, -0}},
		// SHOVEL is between F and C
		"SHOVEL": Between{First: Symbol{Name: "F"}, Second: Symbol{Name: "C"}},
		// F is at 9960,13817
		"F": Value{Point{9960, 13817}},
		// D is between E and B
		"D": Between{First: Symbol{Name: "E"}, Second: Symbol{Name: "B"}},
	}

	assert.Equal(t, Point{10185, 13797}, st["SHOVEL"].Evaluate(st).p)
}

func TestFullPath(t *testing.T) {
	lines := []string{
		"A is at 10606,13707",
		"B is +17,-161 from A",
		"C is -91,+60 from D",
		"E is at 10379,13888",
		"G is +0,-0 from H",
		"SHOVEL is between F and C",
		"F is at 9960,13817",
		"D is between E and B",
	}
	st := SymbolTable{}
	for _, line := range lines {
		sym, expr := ParseOneLine(line)
		st[sym] = expr
	}
	assert.Equal(t, Point{10185, 13797}, st["SHOVEL"].Evaluate(st).p)

}
