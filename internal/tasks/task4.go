package tasks

import (
	"fmt"
	"math"
	"slices"
)

func readBarcodes(input []byte) [][]byte {
	var result [][]byte
	current := []byte{}

	for _, value := range input {
		if value == '\n' && len(current) > 0 {
			result = append(result, current)
			current = []byte{}
			continue
		}

		current = append(current, value)
	}

	if len(current) > 0 {
		result = append(result, current)
	}

	return result
}

func findMinimumInstructions(barcode []byte) int {
	for length := 1; length < len(barcode); length++ {
		expectedColors := slices.Clone(barcode[0:length])
		allColorsMatch := true

		maxParts := int(math.Ceil(float64(len(barcode)) / float64(length)))

		for part := 1; part < maxParts; part++ {
			for i := 0; i < length; i++ {
				letterIndex := part*length + i
				if letterIndex >= len(barcode) {
					continue
				}

				color := barcode[part*length+i]

				if color == '?' {
					continue
				}

				if expectedColors[i] == '?' {
					expectedColors[i] = color
				} else {
					if color != expectedColors[i] {
						allColorsMatch = false
						break
					}
				}
			}

			if !allColorsMatch {
				break
			}
		}

		if allColorsMatch {
			return length
		}
	}

	return len(barcode)
}

func analyzeBarCodes(barcodes [][]byte) int {
	result := 0

	for _, barcode := range barcodes {
		result += findMinimumInstructions(barcode)
	}

	return result
}

func Task4(input []byte) {
	barcodes := readBarcodes(input)

	fmt.Printf("Result (part 1): %d\n", analyzeBarCodes(barcodes))

	singleBarCode := []byte{}
	for _, value := range input {
		if value != '\n' {
			singleBarCode = append(singleBarCode, value)
		}
	}

	fmt.Printf("Result (part 2): %d\n", findMinimumInstructions(singleBarCode))
}
