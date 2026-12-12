package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGeneratePassword(t *testing.T) {
	tests := []struct {
		name   string
		seed   string
		start  uint64
		length int
		want   string
	}{
		{"example", "abcde", 60, 8, "dceacbed"},
		{"first step", "abcde", 1, 6, "abcdea"},

		{"example with big start", "abcde", 100000000000060, 8, "edebcaac"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generatePassword(tt.seed, tt.start, tt.length)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSegPos(t *testing.T) {
	tests := []struct {
		name    string
		seedLen int
		index   uint64
		wantSeg int
		wantPos int
	}{
		{"easy 1", 5, uint64(1), 0, 1},
		{"easy 2", 5, uint64(5), 0, 5},
		{"easy 3", 5, uint64(6), 1, 1},
		{"easy 4", 5, uint64(7), 2, 1},
		{"easy 5", 5, uint64(8), 2, 2},
		{"example[1]", 5, uint64(60), 10, 10},
		{"example[2]", 5, uint64(61), 11, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seg, pos := segPos(tt.seedLen, tt.index)
			assert.Equal(t, tt.wantSeg, seg)
			assert.Equal(t, tt.wantPos, pos)
		})
	}
}

func TestPasswordLetter(t *testing.T) {
	tests := []struct {
		name string
		seed string
		n    uint64
		want byte
	}{
		{"from salt", "abcde", 1, 'a'},
		{"from salt 2", "abcde", 5, 'e'},
		{"easy 6", "abcde", 6, 'a'},
		{"easy 7", "abcde", 7, 'c'},
		{"easy 8", "abcde", 8, 'b'},
		{"easy 9", "abcde", 9, 'e'},
		{"easy 10", "abcde", 10, 'd'},
		{"example[1]", "abcde", 60, 'd'},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, passwordLetter(tt.seed, tt.n))
		})
	}
}
