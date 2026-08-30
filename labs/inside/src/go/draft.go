package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Inside(arr []int, target int) bool {
	// @DROP
	for _, v := range arr {
		if v == target {
			return true
		}
	}
	return false
	// @KEEP
	return false
}

func main() {
	var sarr string
	var target int
	fmt.Scan(&sarr, &target)
	if Inside(ParseArray(sarr), target) {
		fmt.Println("true")
	} else {
		fmt.Println("false")
	}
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
