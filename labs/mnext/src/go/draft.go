package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Mnext(arr []int) []int {
	// @DROP
	hasWoman := func(i int) bool {
		return i >= 0 && i < len(arr) && arr[i] < 0
	}
	var out []int
	for i, v := range arr {
		if v > 0 && (hasWoman(i-1) || hasWoman(i+1)) {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
	// @KEEP
	return nil
}

func main() {
	var sarr string
	fmt.Scan(&sarr)
	PrintSlice(Mnext(ParseArray(sarr)))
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
