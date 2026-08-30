package main

import (
	"fmt"
	"strconv"
	"strings"
)

func HasSubseq(arr []int, seq []int, pos int) bool {
	// @DROP
	for i := range seq {
		if pos+i >= len(arr) || arr[pos+i] != seq[i] {
			return false
		}
	}
	return true
	// @KEEP
	return false
}

func Subseq(arr []int, seq []int) int {
	// @DROP
	for i := range arr {
		if HasSubseq(arr, seq, i) {
			return i
		}
	}
	return -1
	// @KEEP
	return 0
}

func main() {
	var sarr string
	var sseq string
	fmt.Scan(&sarr, &sseq)
	fmt.Println(Subseq(ParseArray(sarr), ParseArray(sseq)))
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
