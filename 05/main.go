package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gonum.org/v1/gonum/stat/combin"
)

type buttonFunc func(int) int

type Microwave struct {
	displayState   int
	buttonNames    []string
	buttonHandlers map[string]buttonFunc
}

func (m *Microwave) reset() {
	m.displayState = 0
}

func (m *Microwave) pressOneButton(buttonName string) bool {
	buttonFunc, ok := m.buttonHandlers[buttonName]
	if !ok {
		panic(fmt.Sprintf("no func for %s", buttonName))
	}
	ret := buttonFunc(m.displayState)
	// safety feature
	if ret < 10000 {
		m.displayState = ret
		return true
	} else {
		// no state change!
		return false
	}
}

func Must[T any](obj T, err error) T {
	if err != nil {
		panic(err)
	}
	return obj
}

func buttonFuncFromString(buttonDef string) buttonFunc {
	// [9] [*9] [/2] [1->9] [oct] [bksp]
	if buttonDef == "oct" {
		return func(i int) int {
			tmp := fmt.Sprintf("%o", i)
			return Must(strconv.Atoi(tmp))
		}
	}
	if buttonDef == "bksp" {
		return func(i int) int {
			lastDigit := i % 10
			i -= lastDigit
			i /= 10
			return i
		}
	}

	reDivide := regexp.MustCompile(`^/(\d+)$`)
	reMultiply := regexp.MustCompile(`^\*(\d+)$`)
	reReplace := regexp.MustCompile(`^(\d+)->(\d+)$`)
	reInsertDigit := regexp.MustCompile(`^\d$`)

	if m := reDivide.FindStringSubmatch(buttonDef); m != nil {
		param := Must(strconv.Atoi(m[1]))
		return func(i int) int { return i / param }
	}
	if m := reMultiply.FindStringSubmatch(buttonDef); m != nil {
		param := Must(strconv.Atoi(m[1]))
		return func(i int) int { return i * param }
	}
	if matches := reReplace.FindStringSubmatch(buttonDef); matches != nil {
		from, to := matches[1], matches[2]
		return func(i int) int {
			tmp := strings.ReplaceAll(strconv.Itoa(i), from, to)
			return Must(strconv.Atoi(tmp))
		}
	}
	if matches := reInsertDigit.FindStringSubmatch(buttonDef); matches != nil {
		digit := Must(strconv.Atoi(matches[0]))
		return func(i int) int { return i*10 + digit }
	}
	return nil
}

func makeMicrowave(buttonDefs []string) *Microwave {
	handlers := make(map[string]buttonFunc)
	for _, bname := range buttonDefs {
		handlers[bname] = buttonFuncFromString(bname)
	}
	return &Microwave{buttonHandlers: handlers, buttonNames: buttonDefs}
}

func makeMicrowaveWithState(buttonDefs []string, state int) *Microwave {
	m := makeMicrowave(buttonDefs)
	m.displayState = state
	return m
}

func uniqueValuesForKeypresses(buttonDefs []string, maxNumKeys int) []int {
	found := make(map[int]int)
	m := makeMicrowave(buttonDefs)

	for n := 1; n <= maxNumKeys; n++ {
		lengths := slices.Repeat([]int{len(m.buttonNames)}, n)
		sequences := combin.Cartesian(lengths)
		for _, sequence := range sequences {
			m.reset()
			for _, s := range sequence {
				m.pressOneButton(m.buttonNames[s])
			}
			found[m.displayState] += 1
		}
	}

	return slices.Collect(maps.Keys(found))
}

func allUniqueValues(buttonDefs []string) []int {
	visited := map[int]bool{0: true}
	toVisit := []int{0}

	for len(toVisit) > 0 {
		state := toVisit[0]
		toVisit = toVisit[1:]
		for _, button := range buttonDefs {
			m := makeMicrowaveWithState(buttonDefs, state)
			ok, newState := m.pressOneButton(button), m.displayState
			if ok {
				if !visited[newState] {
					visited[newState] = true
					toVisit = append(toVisit, newState)
				}
			}
		}
	}

	return slices.Collect(maps.Keys(visited))
}

func readMicrowaveFromFile(fn string) []string {
	f, err := os.Open(fn)
	if err != nil {
		panic("open")
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		panic("empty file?")
	}
	def := sc.Text()
	return splitDef(def)
}

func main() {
	// for testing
	// buttonDefs := splitDef("[9] [*9] [/2] [1->9] [oct] [bksp]")
	buttonDefs := readMicrowaveFromFile("input.txt")

	// part 1
	// vals := uniqueValuesForKeypresses(buttonDefs, 3)

	// part 2
	vals := allUniqueValues(buttonDefs)

	sum := 0
	for _, v := range vals {
		sum += v
	}
	fmt.Println(sum)

}

func splitDef(def string) []string {
	def = strings.ReplaceAll(def, "[", "")
	def = strings.ReplaceAll(def, "]", "")
	return strings.Split(def, " ")
}
