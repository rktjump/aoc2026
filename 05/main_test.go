package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const FANCY_MICROWAVE_DEF = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func makeFancyMicrowave() *Microwave {
	return makeMicrowave(splitDef(FANCY_MICROWAVE_DEF))
}

func TestMicrowave(t *testing.T) {
	mw := Microwave{
		buttonHandlers: map[string]buttonFunc{
			"9":  func(i int) int { return i*10 + 9 },
			"*9": func(i int) int { return i * 9 },
		},
	}
	mw.pressOneButton("9")
	mw.pressOneButton("*9")
	assert.Equal(t, 81, mw.displayState)
}

func TestFancyMicrowave(t *testing.T) {
	testCases := []struct {
		buttons        []string
		expectedResult int
	}{
		{[]string{}, 0},
		{[]string{"9", "oct", "bksp"}, 1},
		{[]string{"9", "/2", "/2"}, 2},
		{[]string{"9", "/2"}, 4},
		{[]string{"9", "oct", "/2"}, 5},
		{[]string{"9", "*9", "bksp"}, 8},
		{[]string{"9"}, 9},
		{[]string{"9", "oct"}, 11},
		{[]string{"9", "oct", "oct"}, 13},
		{[]string{"9", "/2", "*9"}, 36},
		{[]string{"9", "*9", "/2"}, 40},
		{[]string{"9", "9", "/2"}, 49},
		{[]string{"9", "*9"}, 81},
		{[]string{"9", "*9", "1->9"}, 89},
		{[]string{"9", "9"}, 99},
		{[]string{"9", "oct", "9"}, 119},
		{[]string{"9", "*9", "oct"}, 121},
		{[]string{"9", "9", "oct"}, 143},
		{[]string{"9", "*9", "*9"}, 729},
		{[]string{"9", "*9", "9"}, 819},
		{[]string{"9", "9", "*9"}, 891},
		{[]string{"9", "9", "9"}, 999},
	}

	for _, tt := range testCases {
		t.Run(strings.Join(tt.buttons, " "), func(t *testing.T) {
			fm := makeFancyMicrowave()
			for _, button := range tt.buttons {
				fm.pressOneButton(button)
			}
			assert.Equal(t, tt.expectedResult, fm.displayState)
		})
	}
}

func TestAllPresses(t *testing.T) {
	sum := 0
	vals := allUniqueValues(splitDef(FANCY_MICROWAVE_DEF))
	for _, v := range vals {
		sum += v
	}

	assert.Equal(t, 35332647, sum)
}
