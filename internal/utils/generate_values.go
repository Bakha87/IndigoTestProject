package utils

import "math/rand"

func GenerateValues(n int) []int {
	values := make([]int, n)
	for i := 0; i < n; i++ {
		values[i] = rand.Intn(1000)
	}
	return values
}
