package floor

import (
	"os"
	"strings"
)

func ReadFile() []string {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		return nil
	}
	contents := strings.TrimSpace(string(file))
	characters := make([]string, len(contents))
	for i, char := range contents {
		characters[i] = string(char)
	}
	return characters
}

func ExactFloor() int {
	var input = ReadFile()
	var floor int
	for i := range input {
		if input[i] == "(" {
			floor += 1
		}
		if input[i] == ")" {
			floor -= 1
		}
	}
	return floor
}

func ExactPosition() int {
	var basementFloor int
	var input = ReadFile()
	var floor int

	for i := range input {
		switch input[i] {
		case "(":
			floor++
		case ")":
			floor--
		}

		if floor == -1 {
			basementFloor = i + 1
			return basementFloor
		}
	}
	return basementFloor
}
