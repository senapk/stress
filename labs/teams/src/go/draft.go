package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Pair struct {
	One int
	Two int
}

func (p Pair) String() string {
	return fmt.Sprintf("(%v, %v)", p.One, p.Two)
}

func Teams(arr []int) []Pair {
	// @DROP
	if len(arr) == 0 {
		return nil
	}
	out := []Pair{{arr[0], 1}}
	for i := 1; i < len(arr); i++ {
		last := &out[len(out)-1]
		if last.One == arr[i] {
			last.Two++
		} else {
			out = append(out, Pair{arr[i], 1})
		}
	}
	return out
	// @KEEP
	return nil
}

func main() {
	var sarr string
	fmt.Scan(&sarr)
	PrintSlice(Teams(ParseArray(sarr)))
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
