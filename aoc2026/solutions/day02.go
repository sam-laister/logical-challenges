package solutions

import (
	"fmt"
	"strings"
)

const WAYPOINTS = "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
const WAYPOINTS_LEN = 48

func Day02PartA(input string, verbose bool) (int, error) {
	ptr := 1
	totalDist := 0

	for _, p := range input {
		diff, err := findNext(ptr, p)
		if err != nil {
			return 0, err
		}

		totalDist += diff
		ptr = (ptr + diff) % WAYPOINTS_LEN

		if verbose {
			fmt.Printf("dist: +%d, ptr: %d, p: %c\n", diff, ptr, p)
		}
	}

	return totalDist, nil
}

func findNext(start int, waypoint rune) (int, error) {
	if start < 0 || start > len(WAYPOINTS) {
		return 0, fmt.Errorf("start %d out of range [0, %d]", start, len(WAYPOINTS))
	}

	i := strings.IndexRune(WAYPOINTS[start:]+WAYPOINTS, waypoint)
	if i == -1 {
		return 0, fmt.Errorf("waypoint %q not found from index %d", waypoint, start)
	}

	return i + 1, nil
}

func Day02PartB(input string, verbose bool) (int, error) {
	_ = strings.Split(input, "\n")
	return 0, nil
}
