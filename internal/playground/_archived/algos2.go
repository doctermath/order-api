package main

import (
	"fmt"
)

func main() {
	al := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	az := rso(al)
	fmt.Println(az)

	bl := []string{"1", "7", "2", "3", "4", "5", "3", "4", "5", "1"}
	bz := cwf(bl)
	fmt.Println(bz)

	cz := rds(bl)
	fmt.Println(cz)

}

func cwf(s []string) map[string]int {
	freq := make(map[string]int)
	for _, w := range s {
		freq[w]++
	}

	return freq
}

func rds(s []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(s))

	for _, x := range s {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func rso(s []int) []int {
	i, j := 0, len(s)-1
	for i < j {
		s[i], s[j] = s[j], s[i]
		i++
		j--
	}
	return s
}
