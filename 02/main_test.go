package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRobots(t *testing.T) {
	assert.Equal(t, uint(11), runRobot("roygbv"))
	assert.Equal(t, uint(30), runRobot("vbgyor"))
	assert.Equal(t, uint(35), runRobot("vvvvvv"))
}

func TestRearrange(t *testing.T) {
	// So, the program rybryb could be rearranged into rrbbyy, giving a total distance of 32.
	assert.Equal(t, "rrbbyy", rearrange("rybryb"))
	// The program vrvbvg could be rearranged into rvvvbg, a total distance of 33.
	assert.Equal(t, "rvvvbg", rearrange("vrvbvg"))
	assert.Equal(t, uint(33), runRobot(rearrange("vrvbvg")))
	// The program groovyyoyo could be rearranged for a total distance of 55.
	assert.Equal(t, uint(55), runRobot(rearrange("groovyyoyo")))
	// The program roygbvroygbvroygbv could be rearranged for a total distance of 103.
	assert.Equal(t, uint(103), runRobot(rearrange("roygbvroygbvroygbv")))

}
