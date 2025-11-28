package elves

import (
	"os"
	"sort"
	"strconv"
	"strings"
) 

type Box struct {
	l, w, h int
}


func ReadFile() []Box {
	var result []Box
	file, err := os.ReadFile("day2.txt")
	if err != nil {
		return nil
	}
	lines := strings.Split(string(file), "\n")
	for _, line := range lines{
		line := strings.TrimSpace(line)
		parts := strings.Split(line, "x")
		l, _ := strconv.Atoi(parts[0])
		w, _ := strconv.Atoi(parts[1])
		h, _ := strconv.Atoi(parts[2])
		
		s:= Box{
			l, w, h ,
		}
		result = append(result, s)
	}
	return result
}
 
func CalculateSurfaceArea(l int, w int, h int) int {
	return (2 * l * w) + (2 * w * h) + (2 * h * l)
}
func CheckSmallArea(l int, w int, h int) int {
	sides := []int{l, w, h}
	sort.Ints(sides)
	area := sides[0] * sides[1]
	return area
}

func ElvesPresent(l int, w int, h int)int{
	return CalculateSurfaceArea(l, w, h) + CheckSmallArea(l, w, h)
}