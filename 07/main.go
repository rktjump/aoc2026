package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

type Expression interface{ Evaluate(st SymbolTable) Value }
type SymbolTable map[string]Expression
type Point struct{ x, y int }

type Symbol struct{ Name string }

type Value struct{ p Point }

type From struct {
	From  Expression
	Delta Point
}
type Between struct {
	First, Second Expression
}

func (v Value) Evaluate(_ SymbolTable) Value { return v }

func (s Symbol) Evaluate(st SymbolTable) Value {
	return st[s.Name].Evaluate(st)
}

func (f From) Evaluate(st SymbolTable) Value {
	vFrom := f.From.Evaluate(st)
	return Value{Point{vFrom.p.x + f.Delta.x, vFrom.p.y + f.Delta.y}}
}

func (b Between) Evaluate(st SymbolTable) Value {
	v1p := b.First.Evaluate(st).p
	v2p := b.Second.Evaluate(st).p
	return Value{Point{(v1p.x + v2p.x) / 2, (v1p.y + v2p.y) / 2}}
}

func Must[T any](obj T, err error) T {
	if err != nil {
		panic(err)
	}
	return obj
}

func PointFromStrings(xs, ys string) Point {
	x, err := strconv.Atoi(xs)
	if err != nil {
		panic(err)
	}
	y, err := strconv.Atoi(ys)
	if err != nil {
		panic(err)
	}
	return Point{x, y}

}

func ParseOneLine(line string) (string, Expression) {
	// A is at 10606,13707
	reValue := regexp.MustCompile(`^(\w+) is at (\d+),(\d+)$`)
	// B is +17,-161 from A
	reFrom := regexp.MustCompile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
	// SHOVEL is between F and C
	reBetween := regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)

	if m := reValue.FindStringSubmatch(line); m != nil {
		return m[1], Value{PointFromStrings(m[2], m[3])}
	}
	if m := reFrom.FindStringSubmatch(line); m != nil {
		return m[1], From{Delta: PointFromStrings(m[2], m[3]), From: Symbol{m[4]}}
	}
	if m := reBetween.FindStringSubmatch(line); m != nil {
		return m[1], Between{
			First: Symbol{m[2]}, Second: Symbol{m[3]},
		}
	}
	return "", nil
}

func readLines(fn string) []string {
	ret := []string{}
	f, err := os.Open(fn)
	if err != nil {
		panic("open")
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if sc.Err() != nil {
			panic(sc.Err())
		}
		ret = append(ret, line)
	}
	return ret
}

func makeSymbolTable(lines []string) SymbolTable {
	st := SymbolTable{}
	for _, line := range lines {
		sym, expr := ParseOneLine(line)
		st[sym] = expr
	}
	return st
}

func generateZ3Program(lines []string) {
	consts := map[string]int{}
	asserts := []string{}
	for _, line := range lines {
		sym, expr := ParseOneLine(line)
		consts[sym]++
		switch expr := expr.(type) {

		case Value:
			p := expr.p
			asserts = append(asserts,
				fmt.Sprintf("(assert (= %s_x %d))\n",
					sym, p.x))
			asserts = append(asserts,
				fmt.Sprintf("(assert (= %s_y %d))\n",
					sym, p.y))

		case From:
			f := expr.From.(Symbol).Name
			d := expr.Delta
			consts[f]++
			asserts = append(asserts,
				fmt.Sprintf("(assert (= %s_x (+ %d %s_x)))\n",
					sym, d.x, f))
			asserts = append(asserts,
				fmt.Sprintf("(assert (= %s_y (+ %d %s_y)))\n",
					sym, d.y, f))

		case Between:
			f := expr.First.(Symbol).Name
			s := expr.Second.(Symbol).Name
			consts[f]++
			consts[s]++
			asserts = append(asserts,
				fmt.Sprintf("(assert (= (* 2 %s_x) (+ %s_x %s_x)))\n",
					sym, f, s))
			asserts = append(asserts,
				fmt.Sprintf("(assert (= (* 2 %s_y) (+ %s_y %s_y)))\n",
					sym, f, s))
		}
	}

	fmt.Println("(set-logic QF_LRA)")
	for c := range consts {
		fmt.Printf("(declare-const %s_x Real)\n", c)
		fmt.Printf("(declare-const %s_y Real)\n", c)
	}
	for _, a := range asserts {
		fmt.Print(a)
	}
	fmt.Printf("(check-sat)\n")
	fmt.Printf("(get-model)\n")
}

func main() {
	lines := readLines("input.txt")

	st := makeSymbolTable(lines)
	shovel := st["SHOVEL"].Evaluate(st)
	fmt.Printf("; part1: shovel is at %+v\n", shovel.p)

	// part2
	generateZ3Program(lines)
}
