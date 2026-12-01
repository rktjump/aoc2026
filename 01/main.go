package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type kv struct {
	key, value uint
}

type kvSlice []kv

func (s kvSlice) Len() int           { return len(s) }
func (s kvSlice) Less(i, j int) bool { return s[i].value < s[j].value }
func (s kvSlice) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

var _ sort.Interface = kvSlice{}

func nMostCommon(items []uint, n uint) []uint {
	histo := make(map[uint]uint)

	for _, item := range items {
		histo[item] += 1
	}

	var s kvSlice

	for item := range histo {
		s = append(s, kv{key: item, value: histo[item]})
	}

	// sort.Sort(sort.Reverse(s)) // part 1
	sort.Sort(s) // part 2

	ret := make([]uint, n)
	for i := range n {
		fmt.Printf("%d : %d times\n", s[i].key, s[i].value)
		ret[i] = s[i].key
	}
	return ret

}

func readFile(fn string) []uint {
	var ret []uint
	f, err := os.Open(fn)
	if err != nil {
		panic("open")
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		txt := sc.Text()
		if err := sc.Err(); err != nil {
			panic(err)
		}
		val, err := strconv.ParseUint(txt, 10, 32)
		if err != nil {
			panic("ParseUint")
		}
		ret = append(ret, uint(val))
	}
	return ret
}

func main() {
	// data := readFile("example.txt") // for testing
	data := readFile("input.txt")
	three := nMostCommon(data, 3)
	fmt.Printf("%+v\n", three)
	mult := three[0] * three[1] * three[2]
	fmt.Println(mult)
}
