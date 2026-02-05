package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello Playgroud")
	/*hel := reverseSlice([]int{1, 2, 3, 4, 5, 6, 7})
	fmt.Println(hel)*/

	wei := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	reverseSlice2(&wei)
	fmt.Println("wei", wei)
}

func reverseSlice(nums []int) []int {
	var j = len(nums) - 1

	for i := range nums {
		val := nums[i]
		wiz := nums[j]

		nums[i] = wiz
		nums[j] = val

		if i > j/2 {
			return nums
		}
		j--
	}
	return nums
}

func reverseSlice2(nums *[]int) {
	var i int
	for i <= len(*nums)/2 {
		fmt.Println(i)
		(*nums)[i], (*nums)[len(*nums)-(i+1)] = (*nums)[len(*nums)-(i+1)], (*nums)[i]
		i++
	}
}

// {1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
func reverseSlice3(nums []int) {
	i, j := 0, len(nums)-1

	for i < j {
		nums[i], nums[j] = nums[j], nums[i]
		i++
		j--
	}

}
