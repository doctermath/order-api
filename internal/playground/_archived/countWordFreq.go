package main

import "fmt"

func main() {
	s := []string{"a", "b", "c", "a", "a", "b"}
	a := cwf(s)
	fmt.Println(a)

	b := rds(s)
	fmt.Println(b)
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
