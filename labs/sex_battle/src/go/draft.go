package main

import (
	"fmt"
	"strconv"
	"strings"
)

func SexBattle(arr []int) string {
	// @DROP
	menSum, womenSum := 0, 0
	men, women := 0, 0
	for _, v := range arr {
		if v > 0 {
			men++
			menSum += Abs(v)
		} else {
			women++
			womenSum += Abs(v)
		}
	}
	if men > 0 {
		menSum /= men
	}
	if women > 0 {
		womenSum /= women
	}
	if menSum == womenSum {
		return "draw"
	}
	if menSum > womenSum {
		return "men"
	}
	return "women"
	// @KEEP
	return ""
}

func main() {
	var sarr string
	fmt.Scan(&sarr)
	fmt.Println(SexBattle(ParseArray(sarr)))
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
