package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func findProgram(barcode string, progLength int) (string, bool) {
	if progLength > len(barcode) {
		return "", false
	}
	progRunes := []rune(barcode[:progLength])
	for ibc, runeBarcode := range barcode {
		ipr := ibc % len(progRunes)
		runeExpr := progRunes[ipr]
		if runeExpr != '?' {
			if runeBarcode != '?' {
				if runeExpr != runeBarcode {
					return "", false
				}
			}
		} else {
			if runeBarcode != '?' {
				fmt.Printf("prog[%d] := %c\n", ipr, runeBarcode)
				progRunes[ipr] = runeBarcode
			}
		}
	}
	return string(progRunes), true
}

func programLength(barcode string) int {
	for i := 1; i <= len(barcode); i++ {
		if p, ok := findProgram(barcode, i); ok {
			fmt.Printf("%s: program is %s {%d}\n", barcode, p, i)
			return i
		}
	}
	// not reached - the above will always find a program,
	// worst case is the program being same length as barcode
	return -1
}

func readBarcodesFromFile(fn string) []string {
	f, err := os.Open(fn)
	if err != nil {
		panic("open")
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
		if err := sc.Err(); err != nil {
			panic(err)
		}
	}
	return lines
}

func part1(barcodes []string) int {
	sum := 0
	for _, b := range barcodes {
		sum += programLength(b)
	}
	return sum
}

func part2(barcodes []string) int {
	bigBarcode := strings.Join(barcodes, "")
	return programLength(bigBarcode)
}

func main() {
	barcodes := readBarcodesFromFile("input.txt")
	// sum := part1(barcodes)
	sum := part2(barcodes)
	fmt.Println(sum)
}
