package tasks

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func Task1(input []byte) {
	container_ids := strings.Split(string(input), "\n")
	counts := make(map[int]int)

	for _, id := range container_ids {
		if id == "" {
			continue
		}

		id_as_number, err := strconv.Atoi(id)
		if err != nil {
			panic(err)
		}

		counts[id_as_number] = counts[id_as_number] + 1
	}

	ids_sorted_by_amount := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[b], counts[a])
	})

	if len(ids_sorted_by_amount) < 3 {
		panic("Expected to have at least 3 different ids")
	}

	result_part1 := ids_sorted_by_amount[0] * ids_sorted_by_amount[1] * ids_sorted_by_amount[2]

	fmt.Printf("Result (part 1): %d\n", result_part1)

	last_id_index := len(ids_sorted_by_amount) - 1
	result_part2 := ids_sorted_by_amount[last_id_index] * ids_sorted_by_amount[last_id_index-1] * ids_sorted_by_amount[last_id_index-2]

	fmt.Printf("Result (part 2): %d\n", result_part2)
}
