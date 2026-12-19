package solutions

import (
	"fmt"
	"strconv"
	"strings"
)

func Day01PartA(input string, verbose bool) (int, error) {
	ids := strings.Split(input, "\n")
	m := make(map[string]int)

	// sort into map
	for _, id := range ids {
		trimId := strings.TrimSpace(id)
		if m[trimId] == 0 {
			m[trimId] = 1
		} else {
			m[trimId] = m[trimId] + 1
		}
	}

	// get top 3
	total := 1

	for range 3 {
		currentMax := -1
		maxKey := ""

		for key, amount := range m {

			if amount >= currentMax {
				currentMax = amount
				maxKey = key
			}
		}

		if currentMax == -1 || maxKey == "" {
			return 0, fmt.Errorf("Something went wrong finding top 3 values")
		}

		keyInt, err := strconv.Atoi(maxKey)
		if err != nil {
			return 0, err
		}

		total = total * keyInt
		delete(m, maxKey)
	}

	return total, nil
}

func Day01PartB(input string, verbose bool) (int, error) {
	_ = strings.Split(input, "\n")
	return 0, nil
}
