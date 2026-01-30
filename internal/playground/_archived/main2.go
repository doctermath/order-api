package main

import (
	"errors"
	"fmt"
)

func main() {
	oz := []int{9, 2, 5, 1222, 7, 3, 44, 5, 12, 7, 234, 6, 234, 234, 22, 234, 2}
	her, err := mis(oz)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("max:", her)

	sol := oen(oz)
	fmt.Println("even", sol)

}

// Write a function that returns only the even numbers from a slice of ints.
func oen(s []int) []int {
	even := make([]int, 0, len(s))

	for _, z := range s {
		if z%2 == 0 {
			even = append(even, z)
		}
	}

	return even
}

// Write a function that finds the maximum int in a slice;
// if the slice is empty, return an error
func mis(s []int) (int, error) {

	if len(s) == 0 {
		return 0, errors.New("empty slice")
	}

	max := s[0]

	for _, x := range s {
		if x > max {
			max = x
		}
	}

	return max, nil

}
