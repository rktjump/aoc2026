package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
)

func segPos(seedLen int, index1 uint64) (seg int, pos int) {
	if index1-1 < uint64(seedLen) {
		return 0, int(index1)
	}
	i0 := index1 - uint64(seedLen) - 1
	// closest smaller triangular number
	seg = int((math.Sqrt(8*float64(i0)+1) - 1) / 2)
	pos = int(i0 - uint64((seg*(seg+1))/2))
	return 1 + seg, 1 + pos
}

// returns 0 based index
func seedIndex(seg, pos, seedLen int) int {
	s, p := seg, pos
	var idx int
	for s > 0 {
		idx = (s-1)*2 - (p - 1)
		if idx < seedLen {
			break
		} else {
			s, p = segPos(seedLen, uint64(1+idx))
		}
	}
	return idx
}

func passwordLetter(seed string, index1 uint64) byte {
	i0 := index1 - 1
	if i0 < uint64(len(seed)) {
		return seed[i0]
	}
	seg, pos := segPos(len(seed), index1)
	is := seedIndex(seg, pos, len(seed))
	return seed[is]
}

func generatePassword(seed string, start uint64, length int) string {
	ret := make([]byte, length)
	for i := range length {
		pos1 := start + uint64(i)
		ret[i] = passwordLetter(seed, pos1)
	}
	return string(ret)
}

func readParamsFromFile(fn string) (seed string, start uint64, length int) {
	reSeed := regexp.MustCompile(`^Seed: (\w+)$`)
	reStart := regexp.MustCompile(`^Password start: (\d+)$`)
	reLength := regexp.MustCompile(`^Password length: (\d+)$`)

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
		if m := reSeed.FindStringSubmatch(line); m != nil {
			seed = m[1]
		}
		if m := reStart.FindStringSubmatch(line); m != nil {
			tmp, err := strconv.Atoi(m[1])
			if err != nil {
				panic(m[0])
			}
			start = uint64(tmp)
		}
		if m := reLength.FindStringSubmatch(line); m != nil {
			length, err = strconv.Atoi(m[1])
			if err != nil {
				panic(m[0])
			}
		}
	}

	return seed, start, length
}

func main() {
	// example data
	// seed, start, length := "abcde", uint64(60), 8
	seed, start, length := readParamsFromFile("input.txt")

	start += 100000000000000 // for part 2
	fmt.Println(generatePassword(seed, start, length))
}
