package tasks

import (
	"bytes"
	"fmt"
	"slices"
)

var pattern = []byte("roygbv")

func travel(route []byte) int {
	current_pos := 0
	distance := 0

	for _, destination := range route {
		// Skip invalid bytes
		if bytes.IndexByte(pattern, destination) == -1 {
			continue
		}

		// If we're currently at destination, we need to do full circle
		if destination == pattern[current_pos] {
			distance++
			current_pos = (current_pos + 1) % len(pattern)
		}

		for pattern[current_pos] != destination {
			distance++
			current_pos = (current_pos + 1) % len(pattern)
		}
	}

	return distance
}

func travelV2(route []byte) int {
	current_pos := byte('r')
	distance := 0

	for _, destination := range route {
		if bytes.IndexByte(pattern, destination) == -1 {
			continue
		}

		distance += distanceBetween(current_pos, destination)
		current_pos = destination
	}

	return distance
}

func findBestInstruction(current_pos byte, remaining_instructions []byte) (best_index int) {
	best_index = -1
	best_distance := 0

	for current_index, instruction := range remaining_instructions {
		distance := distanceBetween(current_pos, instruction)
		if distance > best_distance {
			best_index = current_index
			best_distance = distance
		}

		if distance >= len(pattern) {
			return
		}
	}

	return
}

func constructPart2Route(original_route []byte) []byte {
	remaining_instructions := slices.Clone(original_route)
	new_route := make([]byte, len(original_route))
	current_pos := byte('r')

	for i := 0; i < len(new_route); i++ {
		best_index := findBestInstruction(current_pos, remaining_instructions)
		new_route[i] = remaining_instructions[best_index]
		remaining_instructions = slices.Delete(remaining_instructions, best_index, best_index+1)
	}

	return new_route
}

// Assumes start and end are both part of pattern
func distanceBetween(start, end byte) int {
	pattern_length := len(pattern)
	start_index := bytes.IndexByte(pattern, start)
	end_index := bytes.IndexByte(pattern, end)

	if start_index < end_index {
		return end_index - start_index
	} else {
		return pattern_length - start_index + end_index
	}
}

func Task2(route []byte) {
	fmt.Printf("Result (part 1): %d\n", travel(route))
	fmt.Printf("Result v2 (part 1): %d\n", travelV2(route))

	new_route := constructPart2Route(route)
	fmt.Printf("Result (part 2): %d\n", travelV2(new_route))
}
