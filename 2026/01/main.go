package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	//fileName := os.Args[1]
	fileName := "01/input.dat"
	rawFile, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatalln(err)
	}

	bytes.Split(rawFile, []byte("\n"))
	input := strings.Split(string(rawFile), "\n")

	mostCommon := findNCommon(input, 3, most)
	fmt.Println("Most common: ", mostCommon)

	out := 1
	for _, val := range mostCommon {
		i, err := strconv.Atoi(val)
		if err != nil {
			log.Fatalln(err)
		}
		out *= i
	}
	fmt.Println("Part 1: ", out)

	leastCommon := findNCommon(input, 3, least)
	fmt.Println("Least common: ", mostCommon)

	out = 1
	for _, val := range leastCommon {
		i, err := strconv.Atoi(val)
		if err != nil {
			log.Fatalln(err)
		}
		out *= i
	}
	fmt.Println("Part 1: ", out)
}

//func findNMostCommon(in []string, n int) []string {
//	counts := make(map[string]int, len(in))
//	for _, pattern := range in {
//		if pattern == "" {
//			continue
//		}
//		counts[pattern]++
//	}
//
//	topPatterns := make([]string, n)
//	topCounts := make([]int, n)
//	for pattern, count := range counts {
//		for i := range n {
//			if count > topCounts[i] {
//				topPatterns[i], pattern = pattern, topPatterns[i]
//				topCounts[i], count = count, topCounts[i]
//			}
//		}
//	}
//
//	return topPatterns
//}
//
//func findNLeastCommon(in []string, n int) []string {
//	counts := make(map[string]int, len(in))
//	for _, pattern := range in {
//		if pattern == "" {
//			continue
//		}
//		counts[pattern]++
//	}
//
//	topPatterns := make([]string, n)
//	topCounts := make([]int, n)
//	for pattern, count := range counts {
//		for i := range n {
//			if count < topCounts[i] || topCounts[i] == 0 {
//				topPatterns[i], pattern = pattern, topPatterns[i]
//				topCounts[i], count = count, topCounts[i]
//			}
//		}
//	}
//
//	return topPatterns
//}

type extremity int

const (
	most extremity = iota
	least
)

// findNCommon finds the n most or least common patterns from the input slice (determined by e) and returns those patterns.
func findNCommon(in []string, n int, e extremity) []string {
	counts := make(map[string]int, len(in))
	for _, pattern := range in {
		if pattern == "" {
			continue
		}
		counts[pattern]++
	}

	topPatterns := make([]string, n)
	topCounts := make([]int, n)
	for pattern, count := range counts {
		for i := range n {
			if topCounts[i] == 0 ||
				(e == most && count > topCounts[i]) ||
				(e == least && count < topCounts[i]) {
				topPatterns[i], pattern = pattern, topPatterns[i]
				topCounts[i], count = count, topCounts[i]
			}
		}
	}

	return topPatterns
}
