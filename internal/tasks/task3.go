package tasks

import (
	"fmt"
)

func construct2DSlice(input []byte) [][]bool {
	var result [][]bool
	current := []bool{}

	for _, value := range input {
		switch value {
		// Tree
		case '#':
			current = append(current, true)
		// Not a tree
		case '.':
			current = append(current, false)
		case '\n':
			result = append(result, current)
			current = []bool{}
		default:
			fmt.Printf("Unexpected symbol %s\n", string(value))
			panic("Invalid input")
		}
	}

	if len(current) > 0 {
		result = append(result, current)
	}

	return result
}

func runTask3Part1(parsedInput [][]bool) int {
	result := 0

	for y := 0; y < len(parsedInput)-1; y++ {
		for x := 0; x < len(parsedInput[y])-1; x++ {
			// [y][x] is now the top-left corner
			isTopLeftCornerTree := parsedInput[y][x]

			// No point in checking if top-left corner is not a tree
			if !isTopLeftCornerTree {
				continue
			}

			positionsLeftX := len(parsedInput[y]) - x
			positionsLeftY := len(parsedInput) - y
			maxSquareSize := min(positionsLeftX, positionsLeftY)
			for size := 1; size < maxSquareSize; size++ {
				isTopRightCornerTree := parsedInput[y][x+size]
				isBottomLeftCornerTree := parsedInput[y+size][x]
				isBottomRightCornerTree := parsedInput[y+size][x+size]
				if isTopLeftCornerTree && isTopRightCornerTree && isBottomLeftCornerTree && isBottomRightCornerTree {
					result++
				}
			}

		}
	}

	return result
}

func runTask3Part2(parsedInput [][]bool) int {
	result := 0

	maxSize := min(len(parsedInput[0]), len(parsedInput))

	for size := 1; size < maxSize; size++ {
		for y := 0; y < len(parsedInput)-size; y++ {
			for x := 0; x < len(parsedInput[y])-size; x++ {
				for rotationOffset := 0; rotationOffset < size; rotationOffset++ {
					isTopLeftCornerTree := parsedInput[y][x+rotationOffset]
					isTopRightCornerTree := parsedInput[y+rotationOffset][x+size]
					isBottomLeftCornerTree := parsedInput[y+size-rotationOffset][x]
					isBottomRightCornerTree := parsedInput[y+size][x+size-rotationOffset]
					if isTopLeftCornerTree && isTopRightCornerTree && isBottomLeftCornerTree && isBottomRightCornerTree {
						result++
					}
				}

			}
		}
	}

	return result
}

func Task3(input []byte) {
	parsedInput := construct2DSlice(input)

	fmt.Printf("Result (part 1): %d\n", runTask3Part1(parsedInput))
	fmt.Printf("Result (part 2): %d\n", runTask3Part2(parsedInput))
}
