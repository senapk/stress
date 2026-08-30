package main

import (
	"fmt"
	"strconv"
	"strings"
)

func HalfCompare(arr []int) string {
	// @DROP
	first := 0
	second := 0
	half := len(arr) / 2
	for i, v := range arr {
		if i < half {
			first += Abs(v)
		} else {
			second += Abs(v)
		}
	}
	if first == second {
		return "draw"
	}
	if first > second {
		return "first"
	}
	return "second"
	// @KEEP
	return ""
}

func main() {
	var sarr string
	fmt.Scan(&sarr)
	fmt.Println(HalfCompare(ParseArray(sarr)))
}

func ParseArray(s string) []int {
	var arr []int
	s = strings.Trim(s, "[]")
	if s == "" {
		return arr
	}
	for _, v := range strings.Split(s, ",") {
		i, err := strconv.Atoi(v)
		if err != nil {
			fmt.Println("Error parsing int:", err)
			continue
		}
		arr = append(arr, i)
	}
	return arr
}

func PrintSlice[T any](arr []T) {
	fmt.Print("[")
	for i, v := range arr {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(v)
	}
	fmt.Println("]")
}

func Abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func Contains(arr []int, value int) bool {
	for _, v := range arr {
		if v == value {
			return true
		}
	}
	return false
}
