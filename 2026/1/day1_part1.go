package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
)

func readInputFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}
	return lines, nil
}

func main() {
	lines, err := readInputFile("2026/inputs/input1.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	dict := make(map[string]int)
	for _, line := range lines {
		dict[line]++
	}
	keys := slices.Collect(maps.Keys(dict))

	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(dict[b], dict[a])
	})

	for _, k := range keys {
		fmt.Printf("%s: %d\n", k, dict[k])
	}
}
