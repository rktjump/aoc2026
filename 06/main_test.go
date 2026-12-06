package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCentre(t *testing.T) {
	defs := makeDefs([]string{
		"7-8",
		"6-9,8",
		"1-4,6",
		"5-7,6,2",
		"9-2,4",
		"3-1",
		"8-3",
	})
	g := buildGraph(defs)
	assert.Equal(t, 6, findCentre(g).id)
}
