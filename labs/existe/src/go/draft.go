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
	// @KEEP
	return false
}

func main() {
	var sarr string
	var target int
	fmt.Scan(&sarr, &target)
	var arr = ParseArray(sarr)
	if Inside(arr, target) {
		fmt.Println("true")
	} else {
		fmt.Println("false")
	}
}

// parse string [1,2,3,5] into array of int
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
