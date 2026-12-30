package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

func readInputFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var arr []string
	for scanner.Scan() {
		line := scanner.Text()
		arr = strings.Split(line, "")
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}
	return arr, nil
}

func main() {
	letters, err := readInputFile("2026/inputs/input2.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	//roygbv
	order := []string{"r", "v", "b", "g", "y", "o"}

	rank := make(map[string]int, len(order))
	for i, val := range order {
		rank[val] = i
	}

	slices.SortFunc(letters, func(a, b string) int {
		return cmp.Compare(rank[a], rank[b])
	})

	distance := 0
	cursor := 0
	sequenceMap := map[string]int{"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}

	for _, val := range letters {
		mappedLetterToTravelTo := sequenceMap[val]

		if mappedLetterToTravelTo > cursor {
			distance += mappedLetterToTravelTo - cursor
			cursor = mappedLetterToTravelTo
		} else if mappedLetterToTravelTo < cursor {
			distance += (6 - (cursor - mappedLetterToTravelTo))
			cursor = mappedLetterToTravelTo
		} else {
			distance += 6
		}
	}

	fmt.Print(distance)
}
