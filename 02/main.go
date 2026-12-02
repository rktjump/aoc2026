package main

import (
	"bufio"
	"fmt"
	"os"
)

var WAYPOINTS = map[rune]uint8{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func distance(from, to uint8) uint {
	if from == to {
		return uint(len(WAYPOINTS))
	}
	if from < to {
		return uint(to - from)
	}
	if from > to {
		return uint(uint8(len(WAYPOINTS)) - from + to)
	}
	return 0
}

func runRobot(program string) uint {
	var pos uint = 0
	fmt.Printf("running robot %s\n", program)
	for _, step := range program {
		nextWaypoint := WAYPOINTS[step]
		nextPos := distance(uint8(pos%uint(len(WAYPOINTS))), nextWaypoint)
		fmt.Printf("%c - %d -> %d\n", step, pos, nextPos)
		pos += nextPos
	}
	fmt.Printf("robot %s went %d steps\n", program, pos)
	return pos
}

func readProgram(file string) string {
	f, err := os.Open(file)
	if err != nil {
		panic("open")
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		panic("empty file?")
	}
	prog := sc.Text()
	if err := sc.Err(); err != nil {
		panic(err)
	}
	return prog
}

func rearrange(program string) string {
	var pos uint = 0
	var ret []rune
	steps := make(map[rune]int)
	for _, step := range program {
		steps[step] += 1
	}
	remainingSteps := len(program)
	for remainingSteps > 0 {
		// find step that gets us farthest from pos
		nextStep := findFarthest(pos, steps)
		ret = append(ret, nextStep)
		pos += distance(uint8(pos%uint(len(WAYPOINTS))), WAYPOINTS[nextStep])
		remainingSteps -= 1
		steps[nextStep] -= 1
	}

	return string(ret)

}

func findFarthest(pos uint, steps map[rune]int) rune {
	var best rune
	var bestDist uint
	for step, count := range steps {
		if count != 0 {
			curDist := distance(uint8(pos%uint(len(WAYPOINTS))), WAYPOINTS[step])
			if curDist > bestDist {
				best = step
				bestDist = curDist
			}
		}
	}
	return best
}

func main() {
	program := readProgram("input.txt")
	longerProgram := rearrange(program) // for part 2

	fmt.Println(runRobot(longerProgram))

}
