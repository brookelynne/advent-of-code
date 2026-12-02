package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"os"
)

const (
	inputFilename   = "input.txt"
	exampleFilename = "example.txt"
	newline         = '\n'
	two             = 2
	twelve          = 12
)

func main() {
	example := getLocalFile(exampleFilename)
	fmt.Println("Part 1 (example):", Part1(example))
	fmt.Println("Part 1 (example) using part 2:", Part2(example, two))
	fmt.Println("Part 2 (example):", Part2(example, twelve))

	input := getLocalFile(inputFilename)
	fmt.Println("Part 1 (input):", Part1(input))
	fmt.Println("Part 1 (input) using part 2:", Part2(input, two))
	fmt.Println("Part 2 (input):", Part2(input, twelve))
}

func getLocalFile(filename string) []byte {
	input, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}
	return input
}

// Part1 finds the largest possible joltage from a series of power banks, with two figures of joltage.
func Part1(input []byte) (aggregate int) {
	for _, powerBank := range bytes.Split(input, []byte{newline}) {
		powerBankLength := len(powerBank)
		switch powerBankLength {
		case 0:
			continue
		case 2:
			aggregate += getInteger(powerBank[0], powerBank[1])
		}

		// Initialize our highest values to the first two digits.
		// The runes for 0 through 9 are in order; no need to convert to int to compare.
		h1, h2 := powerBank[0], powerBank[1]

		// find the highest single digit in the string that isn't the last one and assign it to h1,
		// and the next highest to the right of h1 to h2.
		for i, digit := range powerBank {
			if digit > h1 && i != powerBankLength-1 {
				h1 = digit
				h2 = powerBank[i+1]
				continue
			}
			if digit > h2 && i != 0 {
				h2 = digit
			}
		}
		aggregate += getInteger(h1, h2)
	}
	return aggregate
}

// Part2 finds the largest possible joltage from a series of power banks, with 12 figures of joltage.
func Part2(input []byte, figures int) (aggregate int) {
	for _, powerBank := range bytes.Split(input, []byte{newline}) {
		powerBankLength := len(powerBank)
		switch {
		case powerBankLength == 0:
			continue
		case powerBankLength < figures:
			log.Fatal("Power bank too short:", powerBank, " (length: ", powerBankLength, ") for figures: ", figures)
		case powerBankLength == figures:
			aggregate += getInteger(powerBank...)
		}

		// Initialize our highest values to the first figures digits.
		// The runes for 0 through 9 are in order; no need to convert to int to compare.
		joltage := powerBank[:figures]

		for i, digit := range powerBank { // Left to right, check each digit against the highest digit we've seen so far.
			for f := range figures { // Iterate through each figure of joltage from left to right (most to least significant).
				if digit > joltage[f] && i > f && i+(figures-(f+1)) < powerBankLength {
					joltage[f] = digit                 // Reassign the highest digit we've seen so far
					for r := f + 1; r < figures; r++ { // Reassign the rest of the digits to the right of the highest digit we just assigned.
						if i+r >= powerBankLength {
							log.Println("Tried assigning past the length of the power bank:", powerBank, " (length: ", powerBankLength, ") for figures: ", figures, " at index: ", i+r)
							break
						}
						joltage[r] = powerBank[i+r]
					}
					break // Don't keep checking figures because we already claimed this digit for `f`
				}
			}
		}
		aggregate += getInteger(joltage...)
	}
	return aggregate
}

// getInteger takes a slice of bytes and returns their value as an integer, with the order determining the power of 10.
// For example, getInteger2([]byte{'1', '2', '3'}) returns 123.
func getInteger(chars ...byte) (total int) {
	length := len(chars)
	for i, char := range chars {
		total += int(char-'0') * int(math.Pow10(length-1-i))
	}
	return total
}
